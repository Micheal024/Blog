import request from '@/utils/request';
import type { Feedback, FeedbackDailySummary, FeedbackListData, FeedbackUpdateRequest } from '@/types/feedback';
import type { PaginationQuery } from '@/types/request';

/**
 * 获取反馈列表
 * @param params 查询参数
 * @returns Promise<FeedbackListData>
 */
export function getFeedbackList(params: PaginationQuery): Promise<FeedbackListData> {
  return request.get('/admin/feedback', { params });
}

export function getTodayFeedbackSummary(): Promise<FeedbackDailySummary> {
  return request.get('/admin/feedback/summary/today');
}

/**
 * 获取反馈详情
 * @param id 反馈ID
 * @returns Promise<Feedback>
 */
export function getFeedbackDetail(id: number): Promise<Feedback> {
  return request.get(`/admin/feedback/${id}`);
}

/**
 * 更新反馈
 * @param id 反馈ID
 * @param data 更新数据
 * @returns Promise<void>
 */
export function updateFeedback(id: number, data: FeedbackUpdateRequest): Promise<void> {
  return request.put(`/admin/feedback/${id}`, data);
}

/**
 * 删除反馈
 * @param id 反馈ID
 * @returns Promise<void>
 */
export function deleteFeedback(id: number): Promise<void> {
  return request.delete(`/admin/feedback/${id}`);
}
