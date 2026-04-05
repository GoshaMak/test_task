package usecase

import "github.com/samber/do/v2"

var Package = do.Package(
	do.Lazy(NewAuthUsecase),
	do.Lazy(NewRoomsUsecase),
	do.Lazy(NewScheduleUsecase),
	do.Lazy(NewSlotUsecase),
	do.Lazy(NewBookingsUsecase),
)
