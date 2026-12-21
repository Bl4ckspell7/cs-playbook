package api

import (
	"context"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/buildinfo"
)

type metaHandlers struct {
	build         buildinfo.Info
	signInMethods []string
}

func (h metaHandlers) GetMeta(context.Context, apigen.GetMetaRequestObject) (apigen.GetMetaResponseObject, error) {
	return apigen.GetMeta200JSONResponse{
		Version: h.build.Version,
		Commit:  h.build.CommitOrUnknown(),
		BuiltAt: h.build.BuiltAt(),
		// Never null in JSON, even without any method.
		SignInMethods: append([]string{}, h.signInMethods...),
	}, nil
}
