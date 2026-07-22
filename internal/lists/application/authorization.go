package application

import (
	"context"
	"errors"

	"github.com/google/uuid"
	listsdomain "github.com/rudsonalves/go-list/internal/lists/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
)

func CheckAuthorization(
	ctx context.Context,
	authorizer *listsdomain.Authorizer,
	userID uuid.UUID,
	listID uuid.UUID,
	permission listsdomain.Permission,
) error {
	_, err := authorizer.Authorize(
		ctx,
		userID,
		listID,
		permission,
	)
	if errors.Is(err, listsdomain.ErrPermissionDenied) {
		return sharederrors.NewForbidden(
			"Você não possui permissão para esta operação.",
			err,
		)
	}

	return err
}
