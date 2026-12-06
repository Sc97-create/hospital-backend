package rolepermissions

import (
	"hospital-backend/internal/permissions"
	"hospital-backend/internal/roles"
	"hospital-backend/pkg/constants"
)

// moduleActions is the set of CRUD actions a role gets on one module.
type moduleActions struct {
	Module  string
	Actions []string
}

// defaultRolePermissionMatrix is the single place to grant module actions to default roles.
var defaultRolePermissionMatrix = map[string][]moduleActions{
	roles.DefaultRoleDoctor: {
		{Module: constants.Appointment, Actions: []string{permissions.View, permissions.Update}},
		{Module: constants.Prescription, Actions: []string{permissions.Create, permissions.Update, permissions.View}},
		{Module: constants.Patient, Actions: []string{permissions.View, permissions.Update}},
		{Module: constants.Employee, Actions: []string{permissions.View}},
		{Module: constants.Medicine, Actions: []string{permissions.View}},
		{Module: constants.Dashboard, Actions: []string{permissions.View}},
		// lab orders: create + view; status updates stay with lab technician
		{Module: constants.LabOrder, Actions: []string{permissions.Create, permissions.View}},
		// diagnostic centres: read only so a doctor can pick one when creating a lab order
		{Module: constants.DiagnosticCentre, Actions: []string{permissions.View}},
	},
	roles.DefaultRolePharmacist: {
		{Module: constants.Medicine, Actions: []string{permissions.View, permissions.Update, permissions.Create}},
		{Module: constants.Prescription, Actions: []string{permissions.View, permissions.Update}},
		{Module: constants.Billing, Actions: []string{permissions.View, permissions.Update, permissions.Create}},
	},
	roles.DefaultRoleReceptionist: {
		{Module: constants.Patient, Actions: []string{permissions.Create, permissions.View, permissions.Update}},
		{Module: constants.Appointment, Actions: []string{permissions.Create, permissions.View, permissions.Update}},
		// view+create = checkout (POST /billing/create); update = payment confirm / retry link
		{Module: constants.Billing, Actions: []string{permissions.View, permissions.Create, permissions.Update}},
		{Module: constants.Dashboard, Actions: []string{permissions.View}},
		// lab orders: view only (no create/update; no diagnostic_centre)
		{Module: constants.LabOrder, Actions: []string{permissions.View}},
	},
	roles.DefaultRoleNurse: {
		{Module: constants.Patient, Actions: []string{permissions.View}},
		{Module: constants.Appointment, Actions: []string{permissions.View}},
	},
	roles.DefaultRoleHospitalAdmin: {
		{Module: constants.Patient, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
		{Module: constants.Employee, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
		{Module: constants.Medicine, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
		{Module: constants.Department, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
		{Module: constants.Role, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
		{Module: constants.Appointment, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
		{Module: constants.Report, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
		{Module: constants.Prescription, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
		{Module: constants.Billing, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
		{Module: constants.Dashboard, Actions: []string{permissions.View}},
		{Module: constants.LabOrder, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
		{Module: constants.DiagnosticCentre, Actions: []string{permissions.Create, permissions.Update, permissions.View, permissions.Delete}},
	},
	roles.DefaultRoleLabTechnician: {
		// lab orders: view + status/bulk update (no create)
		{Module: constants.LabOrder, Actions: []string{permissions.Update, permissions.View}},
		// diagnostic centres: manage (hospital admin + lab technician; doctor is view only)
		{Module: constants.DiagnosticCentre, Actions: []string{permissions.Create, permissions.Update, permissions.View}},
		{Module: constants.Patient, Actions: []string{permissions.View}},
		{Module: constants.Dashboard, Actions: []string{permissions.View}},
		// view+create = checkout (POST /billing/create); update = payment confirm / retry link
		{Module: constants.Billing, Actions: []string{permissions.View, permissions.Create, permissions.Update}},
	},
	// DefaultRoleAdmin is handled separately via is_admin (full access).
}
