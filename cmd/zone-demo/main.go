package main

import (
	"context"
	loader "example.com/calendar-timezone-loader"
	"fmt"
	"time"
)

func main() {
	source := loader.NewMemorySource(map[string]string{"Asia/Shanghai": "base=+08:00\n"})
	service := loader.NewLoader(source)
	zone, err := service.Load(context.Background(), "Asia/Shanghai")
	if err != nil {
		panic(err)
	}
	meeting := loader.Convert(zone, loader.Appointment{ID: "planning", StartsUTC: time.Unix(0, 0), Zone: zone.Name})
	fmt.Printf("appointment %s uses %s offset %s\n", meeting.ID, zone.Name, meeting.Offset)
}
