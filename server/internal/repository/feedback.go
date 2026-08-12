package repository

import (
	"context"
	"flec_blog/internal/model"
	"time"

	"gorm.io/gorm"
)

// FeedbackRepository 反馈仓储
type FeedbackRepository struct {
	db *gorm.DB
}

// ListByFeedbackTime returns records from one local-time range, newest first.
// The assistant uses it only for read-only operational summaries.
func (r *FeedbackRepository) ListByFeedbackTime(ctx context.Context, start, end time.Time, limit int) ([]model.Feedback, error) {
	var feedbacks []model.Feedback
	err := r.db.WithContext(ctx).
		Where("feedback_time >= ? AND feedback_time < ?", start, end).
		Order("feedback_time DESC").
		Limit(limit).
		Find(&feedbacks).Error
	return feedbacks, err
}

// CountByFeedbackTime returns exact daily status counts while the caller can
// request only a small set of latest items for the assistant summary.
func (r *FeedbackRepository) CountByFeedbackTime(ctx context.Context, start, end time.Time) (total, pending, resolved, closed int64, err error) {
	base := r.db.WithContext(ctx).Model(&model.Feedback{}).Where("feedback_time >= ? AND feedback_time < ?", start, end)
	if err = base.Count(&total).Error; err != nil {
		return
	}
	if err = base.Where("status = ?", "pending").Count(&pending).Error; err != nil {
		return
	}
	if err = base.Where("status = ?", "resolved").Count(&resolved).Error; err != nil {
		return
	}
	err = base.Where("status = ?", "closed").Count(&closed).Error
	return
}

// NewFeedbackRepository 创建反馈仓储实例
func NewFeedbackRepository(db *gorm.DB) *FeedbackRepository {
	return &FeedbackRepository{db: db}
}

// Create 创建反馈
func (r *FeedbackRepository) Create(ctx context.Context, feedback *model.Feedback) error {
	return r.db.WithContext(ctx).Create(feedback).Error
}

// Get 获取反馈详情
func (r *FeedbackRepository) Get(ctx context.Context, id uint) (*model.Feedback, error) {
	var feedback model.Feedback
	err := r.db.WithContext(ctx).First(&feedback, id).Error
	return &feedback, err
}

// List 获取反馈列表（后台）
func (r *FeedbackRepository) List(ctx context.Context, offset, limit int) ([]model.Feedback, int64, error) {
	var feedbacks []model.Feedback
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Feedback{})

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取列表
	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&feedbacks).Error
	return feedbacks, total, err
}

// ExistsByAttachmentURL 检查是否有反馈附件引用该文件
func (r *FeedbackRepository) ExistsByAttachmentURL(url string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Feedback{}).Where("form_content LIKE ?", "%"+url+"%").Count(&count).Error
	return count > 0, err
}

// Update 更新反馈
func (r *FeedbackRepository) Update(ctx context.Context, feedback *model.Feedback) error {
	return r.db.WithContext(ctx).Save(feedback).Error
}

// Delete 删除反馈
func (r *FeedbackRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Feedback{}, id).Error
}

// GetByTicketNo 根据工单号获取反馈
func (r *FeedbackRepository) GetByTicketNo(ctx context.Context, ticketNo string) (*model.Feedback, error) {
	var feedback model.Feedback
	err := r.db.WithContext(ctx).Where("ticket_no = ?", ticketNo).First(&feedback).Error
	return &feedback, err
}
