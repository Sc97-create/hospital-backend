package appointments

import (
	"testing"
	"time"

	admindto "hospital-backend/internal/admins/dto"
	"hospital-backend/internal/appointments/dto"
)

func TestValidateAppointmentFields(t *testing.T) {
	svc := &AppointmentService{}
	future := time.Now().AddDate(0, 0, 1).Format(time.DateOnly)

	tests := []struct {
		name    string
		patient string
		doctor  string
		date    string
		wantErr bool
	}{
		{name: "missing patient", patient: "", doctor: "doc-1", date: future, wantErr: true},
		{name: "missing doctor is allowed", patient: "pat-1", doctor: "", date: future, wantErr: false},
		{name: "past date", patient: "pat-1", doctor: "doc-1", date: "2020-01-01", wantErr: true},
		{name: "success", patient: "pat-1", doctor: "doc-1", date: future, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.validateAppointmentFields(tt.date, tt.patient, tt.doctor)
			if tt.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestParsepagination(t *testing.T) {
	svc := &AppointmentService{}

	limit, offset := svc.parsepagination(0, 0)
	if limit != 0 || offset != 0 {
		t.Fatalf("zero inputs: got limit=%d offset=%d", limit, offset)
	}

	limit, offset = svc.parsepagination(20, 2)
	if limit != 20 || offset != 20 {
		t.Fatalf("page 2: got limit=%d offset=%d", limit, offset)
	}
}

func TestTimesOverlap(t *testing.T) {
	svc := &AppointmentService{}
	aStart := time.Date(2026, 8, 22, 9, 0, 0, 0, time.UTC)
	aEnd := time.Date(2026, 8, 22, 9, 30, 0, 0, time.UTC)
	bStart := time.Date(2026, 8, 22, 9, 15, 0, 0, time.UTC)
	bEnd := time.Date(2026, 8, 22, 9, 45, 0, 0, time.UTC)

	if !svc.timesOverlap(aStart, aEnd, bStart, bEnd) {
		t.Fatal("expected overlap")
	}
	if svc.timesOverlap(aStart, aEnd, aEnd, bEnd) {
		t.Fatal("expected no overlap for adjacent slots")
	}
}

func TestGenerateAppointmentCode(t *testing.T) {
	svc := &AppointmentService{}
	code := svc.generateAppointmentCode()
	if code == "" {
		t.Fatal("expected non-empty code")
	}
}

func TestCreateSlotsUsesClinicClock(t *testing.T) {
	loc := clinicLocation()
	orig := clinicNow
	clinicNow = func() time.Time {
		return time.Date(2026, 11, 6, 22, 3, 0, 0, loc)
	}
	t.Cleanup(func() { clinicNow = orig })

	svc := &AppointmentService{}
	schedule := admindto.GetResponse{
		Starttime:      time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC),
		Endtime:        time.Date(0, 1, 1, 21, 0, 0, 0, time.UTC),
		BreakStarttime: time.Date(0, 1, 1, 13, 0, 0, 0, time.UTC),
		BreakEndtime:   time.Date(0, 1, 1, 14, 0, 0, 0, time.UTC),
		Slotduration:   30,
	}
	slots, err := svc.createSlots(schedule, "2026-11-06")
	if err != nil {
		t.Fatal(err)
	}
	if len(slots) != 0 {
		t.Fatalf("expected no slots at 22:03 IST, got %d", len(slots))
	}
}

func TestNormalizeTimeOfDay(t *testing.T) {
	svc := &AppointmentService{}
	in := time.Date(2026, 8, 22, 14, 30, 15, 0, time.UTC)
	got := svc.normalizeTimeOfDay(in)
	if got.Hour() != 14 || got.Minute() != 30 {
		t.Fatalf("unexpected normalized time: %v", got)
	}
}

func TestFindStatusUsesAppointmentDate(t *testing.T) {
	svc := &AppointmentService{}
	loc := clinicLocation()
	now := time.Now().In(loc)
	// Stored appointment dates are UTC midnight, which is not the same instant as local midnight.
	todayUTC := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	got := svc.findStatus(string(StatusScheduled), todayUTC)
	if got != StatusScheduled {
		t.Fatalf("today status=%s, want %s", got, StatusScheduled)
	}

	got = svc.findStatus(string(StatusOngoing), todayUTC)
	if got != StatusOngoing {
		t.Fatalf("started consult status=%s, want %s", got, StatusOngoing)
	}

	yesterday := todayUTC.AddDate(0, 0, -1)
	got = svc.findStatus(string(StatusScheduled), yesterday)
	if got != StatusMissed {
		t.Fatalf("past day status=%s, want %s", got, StatusMissed)
	}
}

func TestToApptmntModelOptionalDoctorAndTime(t *testing.T) {
	svc := &AppointmentService{}
	future := time.Now().AddDate(0, 0, 1).Format(time.DateOnly)
	base := dto.NewApptmnt{
		PatientID:       "pat-1",
		OrganisationID:  "org-1",
		AppointmentDate: future,
		AppointmentType: "consultation",
		ReasonForVisit:  "opd",
	}

	base.DoctorID = "doc-1"
	withDoctor, err := svc.toApptmntModel(base)
	if err != nil || withDoctor.DoctorID == nil || *withDoctor.DoctorID != "doc-1" {
		t.Fatalf("selected doctor: id=%v err=%v", withDoctor.DoctorID, err)
	}
	if withDoctor.ScheduleID != nil || withDoctor.AppointmentType != "consultation" {
		t.Fatalf("expected type without a time, got %+v", withDoctor)
	}

	base.DoctorID = "  "
	without, err := svc.toApptmntModel(base)
	if err != nil || without.DoctorID != nil {
		t.Fatalf("expected no doctor, got %v err=%v", without.DoctorID, err)
	}
}
