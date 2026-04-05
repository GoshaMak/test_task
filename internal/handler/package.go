package handler

import "github.com/samber/do/v2"

var Package = do.Package(
	do.Lazy(NewAuthHandler),
	do.Lazy(NewRoomHandler),
	do.Lazy(NewScheduleHandler),
	do.Lazy(NewSlotHandler),
	do.Lazy(NewBookingsHandler),
)
