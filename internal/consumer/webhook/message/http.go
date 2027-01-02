package message

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"strings"
	"time"
	dao "unibee/internal/dao/default"
	"unibee/internal/logic/operation_log"
	domainpolicy "unibee/internal/logic/webhook/domainpolicy"
	"unibee/internal/logic/webhook/outbound"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
	"unibee/utility"
)

// webhookHTTPClient is shared by all merchant webhook deliveries. A client created
// per request owns a separate Transport, leaving an idle connection and its read/write
// goroutines behind after every delivery. Keeping one bounded Transport lets requests
// reuse connections and ensures idle connections are retired.
var webhookHTTPClient = outbound.NewClient()

// Database seams for guarding queued and manually resent deliveries.
var (
	insertWebhookLog = func(ctx context.Context, one *entity.MerchantWebhookLog) error {
		_, err := dao.MerchantWebhookLog.Ctx(ctx).Data(one).OmitNil().Insert(one)
		return err
	}
	loadWebhookLogForResend = func(ctx context.Context, logId uint64) (*entity.MerchantWebhookLog, error) {
		var one *entity.MerchantWebhookLog
		err := dao.MerchantWebhookLog.Ctx(ctx).Where(dao.MerchantWebhookLog.Columns().Id, logId).Scan(&one)
		return one, err
	}
	loadMerchantForWebhook = query.GetMerchantById
	// Use the DAO directly so a transient DB failure is returned as an error
	// instead of being collapsed into nil (which would look like a deleted endpoint).
	loadWebhookEndpoint = func(ctx context.Context, id uint64) (*entity.MerchantWebhook, error) {
		if id <= 0 {
			return nil, nil
		}
		var endpoint *entity.MerchantWebhook
		err := dao.MerchantWebhook.Ctx(ctx).Where(dao.MerchantWebhook.Columns().Id, id).OmitEmpty().Scan(&endpoint)
		if err != nil {
			return nil, err
		}
		return endpoint, nil
	}
)

// activeWebhookEndpoint verifies a queued/resent message still targets a live
// endpoint with the exact configured URL. Deleted or modified endpoints must
// not be delivered even if the message was enqueued before the change.
// A non-nil error indicates a transient lookup failure: callers must keep
// retrying rather than treating it as an inactive endpoint.
func activeWebhookEndpoint(ctx context.Context, merchantId uint64, endpointId uint64, rawURL string) (bool, error) {
	endpoint, err := loadWebhookEndpoint(ctx, endpointId)
	if err != nil {
		g.Log().Warningf(ctx, "Webhook_EndpointLookupFailed merchantId:%d endpointId:%d err:%s", merchantId, endpointId, err.Error())
		return false, err
	}
	if !webhookEndpointMatches(endpoint, merchantId, rawURL) {
		g.Log().Warningf(ctx, "Webhook_EndpointInactive skip delivery merchantId:%d endpointId:%d", merchantId, endpointId)
		return false, nil
	}
	return true, nil
}

func webhookEndpointMatches(endpoint *entity.MerchantWebhook, merchantId uint64, rawURL string) bool {
	return endpoint != nil && endpoint.IsDeleted == 0 &&
		endpoint.MerchantId == merchantId && endpoint.WebhookUrl == rawURL
}

func ResentWebhook(ctx context.Context, logId uint64) bool {
	one, err := loadWebhookLogForResend(ctx, logId)
	if err != nil {
		g.Log().Errorf(ctx, "ResentWebhook error:%s", err.Error())
		return false
	}
	utility.Assert(one != nil, "webhook log not found")
	merchant := loadMerchantForWebhook(ctx, one.MerchantId)
	if merchant == nil {
		g.Log().Errorf(ctx, "Webhook_Resend merchant not found merchantId:%d logId:%d", one.MerchantId, one.Id)
		return false
	}
	if err := domainpolicy.ValidateWebhookURL(one.WebhookUrl); err != nil {
		g.Log().Warningf(ctx, "Webhook_Resend domain rejected merchantId:%d endpointId:%d logId:%d", one.MerchantId, one.EndpointId, one.Id)
		return false
	}
	active, lookupErr := activeWebhookEndpoint(ctx, one.MerchantId, uint64(one.EndpointId), one.WebhookUrl)
	if lookupErr != nil || !active {
		return false
	}
	datetime := getCurrentDateTime()
	g.Log().Debugf(ctx, "Webhook_Start POST logId:%d event:%s", one.Id, one.WebhookEvent)
	headers := map[string]string{
		"Content-Type":  "application/json",
		"Msg-id":        one.RequestId,
		"Datetime":      datetime,
		"EventType":     one.WebhookEvent,
		"EventId":       one.WebhookEventId,
		"Authorization": fmt.Sprintf("Bearer %s", merchant.ApiKey),
	}
	body := []byte(one.Body)
	statusCode, res, err := sendWebhookHTTPRequest(ctx, one.WebhookUrl, "POST", body, headers)
	operation_log.AppendOptLog(ctx, &operation_log.OptLogRequest{
		MerchantId:     merchant.Id,
		Target:         fmt.Sprintf("WebhookEndpointLog(%v)", one.Id),
		Content:        "Resent",
		UserId:         0,
		SubscriptionId: "",
		InvoiceId:      "",
		PlanId:         0,
		DiscountCode:   "",
	}, nil)
	ackSuccess := err == nil && strings.Trim(string(res), " ") == "success"
	response := outbound.SanitizeResponse(statusCode, err, ackSuccess)
	g.Log().Infof(ctx, "ResentWebhook logId:%d event:%s response: %s", one.Id, one.WebhookEvent, response)
	return true
}

func SendWebhookRequest(ctx context.Context, webhookMessage *WebhookMessage, reconsumeTimes int) bool {
	utility.Assert(webhookMessage.Data != nil, "param is nil")
	datetime := getCurrentDateTime()
	msgId := generateMsgId()
	err := webhookMessage.Data.Set("eventType", webhookMessage.Event)
	if err != nil {
		g.Log().Errorf(ctx, "Webhook_Send event:%s error:%s", webhookMessage.Event, err.Error())
		return false
	}
	_ = webhookMessage.Data.Set("eventId", webhookMessage.EventId)
	_ = webhookMessage.Data.Set("msgId", msgId)
	_ = webhookMessage.Data.Set("datetime", datetime)
	merchant := loadMerchantForWebhook(ctx, webhookMessage.MerchantId)
	if merchant == nil {
		g.Log().Errorf(ctx, "Webhook_Send merchant not found merchantId:%d", webhookMessage.MerchantId)
		return false
	}
	if err := domainpolicy.ValidateWebhookURL(webhookMessage.Url); err != nil {
		g.Log().Warningf(ctx, "Webhook_Send target rejected merchantId:%d endpointId:%d", webhookMessage.MerchantId, webhookMessage.EndpointId)
		// Commit the queued message: retrying a disallowed target cannot succeed.
		return true
	}
	active, lookupErr := activeWebhookEndpoint(ctx, webhookMessage.MerchantId, webhookMessage.EndpointId, webhookMessage.Url)
	if lookupErr != nil {
		// Transient DB failure: return false so the consumer uses ReconsumeLater.
		return false
	}
	if !active {
		// Commit the queued message so deleted or changed endpoints stop retrying.
		return true
	}
	jsonString, err := webhookMessage.Data.ToJsonString()
	utility.Assert(err == nil, fmt.Sprintf("json format error %s param %s", err, webhookMessage.Data))
	g.Log().Debugf(ctx, "Webhook_Start POST event:%s", webhookMessage.Event)
	body := []byte(jsonString)
	signature, algorithm := SignHMACWebhook(jsonString, merchant.ApiKey)
	headers := map[string]string{
		"Content-Type":          "application/json",
		"Msg-id":                msgId,
		"Datetime":              datetime,
		"EventType":             string(webhookMessage.Event),
		"EventId":               webhookMessage.EventId,
		"Authorization":         fmt.Sprintf("Bearer %s", merchant.ApiKey),
		"X-Signature-Algorithm": algorithm,
		"X-Signature":           signature,
	}
	statusCode, res, err := sendWebhookHTTPRequest(ctx, webhookMessage.Url, "POST", body, headers)
	g.Log().Infof(ctx, "SendWebhookRequest event:%v", webhookMessage.Event)
	// Only the bounded ACK body is used for the existing "success" contract; it
	// is never persisted or logged verbatim to avoid SSRF response echo.
	response := strings.Trim(string(res), " ")
	ackSuccess := err == nil && strings.Compare(response, "success") == 0
	storedResponse := outbound.SanitizeResponse(statusCode, err, ackSuccess)
	g.Log().Debugf(ctx, "Webhook_End POST event:%s response:%s", webhookMessage.Event, storedResponse)
	one := &entity.MerchantWebhookLog{
		MerchantId:     webhookMessage.MerchantId,
		EndpointId:     int64(webhookMessage.EndpointId),
		WebhookUrl:     webhookMessage.Url,
		WebhookEvent:   string(webhookMessage.Event),
		RequestId:      msgId,
		Body:           jsonString,
		ReconsumeCount: reconsumeTimes,
		Response:       storedResponse,
		WebhookEventId: webhookMessage.EventId,
		CreateTime:     gtime.Now().Timestamp(),
		Mamo:           webhookMessage.MetaData,
	}
	if saveErr := insertWebhookLog(ctx, one); saveErr != nil {
		g.Log().Errorf(ctx, "Webhook_SaveLog error %s\n", saveErr.Error())
	}
	return ackSuccess
}

func sendWebhookHTTPRequest(ctx context.Context, url string, method string, data []byte, headers map[string]string) (int, []byte, error) {
	return outbound.Send(ctx, webhookHTTPClient, url, method, data, headers)
}

func generateMsgId() (msgId string) {
	return fmt.Sprintf("%s%s%d", utility.JodaTimePrefix(), utility.GenerateRandomAlphanumeric(5), utility.CurrentTimeMillis())
}

func getCurrentDateTime() (datetime string) {
	return time.Now().Format("2006-01-02T15:04:05+08:00")
}
