package postgres

import (
	"github.com/samber/do/v2"
)

var Package = do.Package(
	do.Lazy(NewDatabase),
	do.Lazy(NewUserRepository),
	do.Lazy(NewRoomRepository),
	do.Lazy(NewScheduleRepository),
	do.Lazy(NewSlotRepository),
	do.Lazy(NewBookingRepository),
)
