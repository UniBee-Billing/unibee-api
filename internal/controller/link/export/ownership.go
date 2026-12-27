package export

import entity "unibee/internal/model/entity/default"

func taskBelongsToMerchantMember(task *entity.MerchantBatchTask, merchantId, memberId uint64) bool {
	return task != nil && merchantId > 0 && memberId > 0 &&
		task.MerchantId == merchantId && task.MemberId == memberId
}

func isMerchantMemberSuspended(member *entity.MerchantMember) bool {
	return member != nil && member.Status == 2
}
