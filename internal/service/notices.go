package service

import (
	"context"
	"example.com/drill-sentinel/internal/domain"
)

func (e *Engine) Publish(ctx context.Context, id string, input domain.PublishNoticeInput) (domain.Notice, error) {
	if err := domain.ValidateNotice(input); err != nil {
		return domain.Notice{}, err
	}
	d, err := e.store.Drill(id)
	if err != nil {
		return domain.Notice{}, err
	}
	if d.Status == domain.Closed {
		return domain.Notice{}, domain.ErrClosed
	}
	n := domain.Notice{ID: e.ids.Next("notice"), DrillID: id, Author: input.Author, Audience: input.Audience, Message: input.Message, Severity: input.Severity, CreatedAt: e.clock.Now()}
	if err = e.store.PutNotice(n); err != nil {
		return domain.Notice{}, err
	}
	if err = e.record(ctx, id, "notice_published", input.Author, "现场通知已发布", "", n.Severity, d.Revision); err != nil {
		return domain.Notice{}, err
	}
	return n, nil
}
