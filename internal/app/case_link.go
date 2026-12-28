package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strconv"

	"github.com/webitel/cases/auth"
	auth_util "github.com/webitel/cases/auth/util"
	"github.com/webitel/cases/internal/api_handler/grpc"
	"github.com/webitel/cases/internal/errors"
	"github.com/webitel/cases/internal/model"
	"github.com/webitel/cases/internal/model/options"
	wlogger "github.com/webitel/webitel-go-kit/infra/logger_client"
	watcherkit "github.com/webitel/webitel-go-kit/pkg/watcher"
)

const maxLinkURLLength = 2048

// linkURLSchemes mirrors the protocols the CRM link form accepts.
var linkURLSchemes = []string{"http", "https", "ftp"}

func validateLinkURL(raw string) error {
	if raw == "" {
		return errors.InvalidArgument("url is required for each link")
	}

	if len(raw) > maxLinkURLLength {
		return errors.InvalidArgument(fmt.Sprintf("link url must not exceed %d bytes", maxLinkURLLength))
	}

	u, err := url.Parse(raw)
	if err != nil {
		return errors.InvalidArgument("link url is not valid", errors.WithCause(err))
	}

	if !slices.Contains(linkURLSchemes, u.Scheme) || u.Hostname() == "" {
		return errors.InvalidArgument("link url must be an absolute http, https or ftp address")
	}

	return nil
}

// In search options extract from context user
// Remove from search options fields functions

func (a *App) CreateCaseLink(creator options.Creator, input *model.CaseLink) (*model.CaseLink, error) {
	caseID := creator.GetParentID()
	if caseID == 0 {
		return nil, errors.InvalidArgument("case id required")
	}

	if input == nil {
		return nil, errors.InvalidArgument("link input required")
	}

	if err := validateLinkURL(input.Url); err != nil {
		return nil, err
	}

	accessMode := auth.Edit
	if creator.GetAuthOpts().IsRbacCheckRequired(model.ScopeCases, accessMode) {
		access, err := a.Store.Case().CheckRbacAccess(creator, creator.GetAuthOpts(), accessMode, caseID)
		if err != nil {
			return nil, err
		}
		if !access {
			return nil, errors.Forbidden("user doesn't have required (EDIT) access to the case")
		}
	}

	if err := a.ensureCaseNotArchived(creator, creator.GetAuthOpts().GetDomainId(), []int64{caseID}); err != nil {
		return nil, err
	}
	link, err := a.Store.CaseLink().Create(creator, input)
	if err != nil {
		return nil, err
	}

	authOpts := creator.GetAuthOpts()
	if input.Author != nil && input.Author.Id != nil {
		authOpts = auth_util.CloneWithUserID(authOpts, int64(*input.Author.Id))
	}

	message, err := wlogger.NewMessage(
		authOpts.GetUserId(),
		authOpts.GetUserIp(),
		wlogger.UpdateAction,
		strconv.FormatInt(caseID, 10),
		input,
	)
	if err == nil {
		_, err = a.wtelLogger.SendContext(context.Background(), authOpts.GetDomainId(), model.ScopeCases, message)
		if err != nil {
			slog.ErrorContext(creator, err.Error())
			err = nil // Do not return error if logging fails
		}
	}

	if notifyErr := a.watcherManager.Notify(
		model.BrokerScopeCaseLinks,
		watcherkit.EventTypeCreate,
		NewLinkWatcherData(authOpts, link, link.Id, authOpts.GetDomainId()),
	); notifyErr != nil {
		slog.ErrorContext(creator, fmt.Sprintf("could not notify link create: %s", notifyErr.Error()))
	}

	return link, nil
}

func (a *App) UpdateCaseLink(updator options.Updator, input *model.CaseLink) (*model.CaseLink, error) {
	linkIDs := updator.GetEtags()
	if len(linkIDs) == 0 {
		return nil, errors.InvalidArgument("link id required")
	}
	caseID := updator.GetParentID()
	if caseID == 0 {
		return nil, errors.InvalidArgument("case id required")
	}

	if slices.Contains(updator.GetMask(), "url") {
		if err := validateLinkURL(input.Url); err != nil {
			return nil, err
		}
	}

	accessMode := auth.Edit
	if updator.GetAuthOpts().IsRbacCheckRequired(grpc.CaseLinkMetadata.GetParentScopeName(), accessMode) {
		access, err := a.Store.Case().CheckRbacAccess(updator, updator.GetAuthOpts(), accessMode, caseID)
		if err != nil {
			return nil, err
		}
		if !access {
			return nil, errors.Forbidden("user doesn't have required (EDIT) access to the case")
		}
	}

	if err := a.ensureCaseNotArchived(updator, updator.GetAuthOpts().GetDomainId(), []int64{caseID}); err != nil {
		return nil, err
	}
	link, err := a.Store.CaseLink().Update(updator, input)
	if err != nil {
		slog.ErrorContext(context.Background(), err.Error())
		return nil, err
	}

	authOpts := updator.GetAuthOpts()
	if input.Author != nil && input.Author.Id != nil {
		authOpts = auth_util.CloneWithUserID(authOpts, int64(*input.Author.Id))
	}

	message, err := wlogger.NewMessage(
		authOpts.GetUserId(),
		authOpts.GetUserIp(),
		wlogger.UpdateAction,
		strconv.FormatInt(caseID, 10),
		input,
	)
	if err == nil {
		_, err = a.wtelLogger.SendContext(context.Background(), authOpts.GetDomainId(), model.ScopeCases, message)
		if err != nil {
			slog.ErrorContext(updator, err.Error())
			err = nil
		}
	}

	if notifyErr := a.watcherManager.Notify(
		model.BrokerScopeCaseLinks,
		watcherkit.EventTypeUpdate,
		NewLinkWatcherData(authOpts, link, link.Id, authOpts.GetDomainId()),
	); notifyErr != nil {
		slog.ErrorContext(updator, fmt.Sprintf("could not notify link update: %s", notifyErr.Error()))
	}

	return link, nil
}

func (a *App) DeleteCaseLink(deleter options.Deleter) (*model.CaseLink, error) {
	linkIDs := deleter.GetIDs()
	if len(linkIDs) == 0 {
		return nil, errors.InvalidArgument("link id required")
	}
	caseID := deleter.GetParentID()
	if caseID == 0 {
		return nil, errors.InvalidArgument("case id required")
	}
	accessMode := auth.Edit
	if deleter.GetAuthOpts().IsRbacCheckRequired(grpc.CaseLinkMetadata.GetParentScopeName(), accessMode) {
		access, err := a.Store.Case().CheckRbacAccess(deleter, deleter.GetAuthOpts(), accessMode, caseID)
		if err != nil {
			return nil, err
		}
		if !access {
			return nil, errors.Forbidden("user doesn't have required (Edit) access to the case")
		}
	}

	if err := a.ensureCaseNotArchived(deleter, deleter.GetAuthOpts().GetDomainId(), []int64{caseID}); err != nil {
		return nil, err
	}
	link, err := a.Store.CaseLink().Delete(deleter)
	if err != nil {
		return nil, err
	}

	authOpts := deleter.GetAuthOpts()
	message, err := wlogger.NewMessage(
		authOpts.GetUserId(),
		authOpts.GetUserIp(),
		wlogger.UpdateAction,
		strconv.FormatInt(caseID, 10),
		link,
	)
	if err == nil {
		_, err = a.wtelLogger.SendContext(context.Background(), authOpts.GetDomainId(), model.ScopeCases, message)
		if err != nil {
			slog.ErrorContext(deleter, err.Error())
			err = nil // Do not return error if logging fails
		}
	}

	if notifyErr := a.watcherManager.Notify(
		model.BrokerScopeCaseLinks,
		watcherkit.EventTypeDelete,
		NewLinkWatcherData(authOpts, link, linkIDs[0], authOpts.GetDomainId()),
	); notifyErr != nil {
		slog.ErrorContext(context.Background(), fmt.Sprintf("could not notify link delete: %s", notifyErr.Error()))
	}

	return link, nil
}

func (a *App) ListCaseLinks(searcher options.Searcher) ([]*model.CaseLink, error) {
	filters := searcher.GetFilter("case_id")
	if len(filters) == 0 {
		return nil, errors.InvalidArgument("case id required")
	}
	accessMode := auth.Read
	if searcher.GetAuthOpts().IsRbacCheckRequired(grpc.CaseLinkMetadata.GetParentScopeName(), accessMode) {
		caseID, err := strconv.Atoi(filters[0].Value)
		if err != nil {
			return nil, errors.InvalidArgument("invalid case id", errors.WithCause(err))
		}
		access, err := a.Store.Case().CheckRbacAccess(searcher, searcher.GetAuthOpts(), accessMode, int64(caseID))
		if err != nil {
			return nil, err
		}
		if !access {
			return nil, errors.Forbidden("user doesn't have required (READ) access to the case")
		}
	}
	links, err := a.Store.CaseLink().List(searcher)
	if err != nil {
		return nil, err
	}
	return links, nil
}

type CaseLinkWatcherData struct {
	link *model.CaseLink
	Args map[string]any
}

func (wd *CaseLinkWatcherData) GetArgs() map[string]any {
	return wd.Args
}

func NewLinkWatcherData(session auth.Auther, link *model.CaseLink, linkId int64, dc int64) *CaseLinkWatcherData {
	return &CaseLinkWatcherData{
		link: link,
		Args: map[string]any{
			"session":   session,
			"obj":       link,
			"id":        linkId,
			"domain_id": dc,
		},
	}
}
