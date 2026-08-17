package zoneloader

import "time"

type Appointment struct {
	ID        string
	StartsUTC time.Time
	Zone      string
}
type LocalAppointment struct {
	ID         string
	LocalStart time.Time
	Offset     time.Duration
}

func Convert(zone Zone, appointment Appointment) LocalAppointment {
	offset := zone.OffsetAt(appointment.StartsUTC)
	return LocalAppointment{ID: appointment.ID, LocalStart: appointment.StartsUTC.Add(offset), Offset: offset}
}
