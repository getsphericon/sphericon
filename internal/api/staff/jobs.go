package staff

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/staff/resources"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) StaffJobsList(ctx context.Context, params staffapi.StaffJobsListParams) (*staffapi.StaffJobList, error) {
	page, err := h.jobs.List(ctx, inputs.JobList(params))
	if err != nil {
		return nil, err
	}
	return mapper.JobListPage(page), nil
}

func (h *Handlers) StaffJobsGet(ctx context.Context, params staffapi.StaffJobsGetParams) (*staffapi.StaffJob, error) {
	row, err := h.jobs.Get(ctx, resources.EntityKey(params.JobId))
	if err != nil {
		return nil, err
	}
	return new(mapper.JobToResource(row)), nil
}

func (h *Handlers) StaffJobsRetry(ctx context.Context, params staffapi.StaffJobsRetryParams) error {
	return h.jobs.Retry(ctx, resources.EntityKey(params.JobId))
}

func (h *Handlers) StaffJobsCancel(ctx context.Context, params staffapi.StaffJobsCancelParams) error {
	return h.jobs.Cancel(ctx, resources.EntityKey(params.JobId))
}

func (h *Handlers) StaffJobsDelete(ctx context.Context, params staffapi.StaffJobsDeleteParams) error {
	return h.jobs.Delete(ctx, resources.EntityKey(params.JobId))
}

func (h *Handlers) StaffJobsListQueues(ctx context.Context) (*staffapi.StaffJobQueueList, error) {
	queues, err := h.jobs.Queues(ctx)
	if err != nil {
		return nil, err
	}
	return mapper.QueuesListPage(pagination.Whole(queues)), nil
}

func (h *Handlers) StaffJobsPauseQueue(ctx context.Context, params staffapi.StaffJobsPauseQueueParams) error {
	return h.jobs.Pause(ctx, params.QueueName)
}

func (h *Handlers) StaffJobsResumeQueue(ctx context.Context, params staffapi.StaffJobsResumeQueueParams) error {
	return h.jobs.Resume(ctx, params.QueueName)
}
