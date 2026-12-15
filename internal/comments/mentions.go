package comments

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"git.bitnp.net/BITNP/guild-go/internal/apperr"
	"git.bitnp.net/BITNP/guild-go/internal/auth"
)

const maxMentions = 20

func normalizeMentions(rawBody, body string, input []Mention) ([]Mention, error) {
	if len(input) > maxMentions {
		return nil, apperr.BadRequest("每条进展最多提及 20 次")
	}
	mentions := append(make([]Mention, 0, len(input)), input...)
	if len(mentions) == 0 {
		return mentions, nil
	}
	leftTrimmed := strings.TrimLeftFunc(rawBody, unicode.IsSpace)
	offset := utf8.RuneCountInString(rawBody[:len(rawBody)-len(leftTrimmed)])
	runes := []rune(body)
	slices.SortFunc(mentions, func(a, b Mention) int {
		return cmp.Compare(a.Start, b.Start)
	})
	lastEnd := 0
	for i, mention := range mentions {
		if mention.Start < offset || mention.End <= mention.Start || mention.End-offset > len(runes) ||
			mention.Subject == "" || strings.TrimSpace(mention.Subject) != mention.Subject {
			return nil, apperr.BadRequest("提及范围无效，请重新选人")
		}
		mention.Start -= offset
		mention.End -= offset
		if mention.Start < lastEnd || mention.End-mention.Start < 2 || runes[mention.Start] != '@' {
			return nil, apperr.BadRequest("提及范围无效，请重新选人")
		}
		lastEnd = mention.End
		mentions[i] = mention
	}
	return mentions, nil
}

func (s *Service) mentionRecipients(ctx context.Context, session auth.Session, request CreateRequest) ([]string, error) {
	if len(request.Mentions) == 0 {
		return nil, nil
	}
	subjects := make([]string, 0, len(request.Mentions))
	for _, mention := range request.Mentions {
		subjects = append(subjects, mention.Subject)
	}
	known, err := s.users.AllExist(ctx, subjects)
	if err != nil {
		return nil, err
	}
	if !known {
		return nil, apperr.BadRequest("不能提及未知用户，请重新选人")
	}
	summaries := s.users.Summaries(ctx, session, subjects)
	body := []rune(request.Body)
	var recipients []string
	for _, mention := range request.Mentions {
		name := summaries.For(mention.Subject).UserName
		if strings.ContainsAny(name, "\r\n") || string(body[mention.Start+1:mention.End]) != name {
			return nil, apperr.BadRequest("提及文字与所选成员不符，请重新选人")
		}
		if request.NotifyQQ && mention.Subject != session.Subject && !slices.Contains(recipients, mention.Subject) {
			if err := s.users.RequireAdmitted(ctx, mention.Subject); err != nil {
				return nil, err
			}
			recipients = append(recipients, mention.Subject)
		}
	}
	return recipients, nil
}

// GetMentionContext checks that the comment still belongs to the node and
// mentions the recipient. The internal handler resolves a fresh admitted
// session for that recipient before calling this method.
func (s *Service) GetMentionContext(ctx context.Context, session auth.Session, nodeID, commentID int64) (MentionContext, error) {
	title, author, err := s.repo.mentionSource(ctx, nodeID, commentID, session.Subject)
	if err == pgx.ErrNoRows {
		return MentionContext{}, apperr.New(http.StatusNotFound, "MENTION_SOURCE_NOT_FOUND", "提及的进展不存在")
	}
	if err != nil {
		return MentionContext{}, err
	}
	return MentionContext{
		NodeTitle:  title,
		SenderName: s.users.SummaryFor(ctx, session, author).UserName,
	}, nil
}
