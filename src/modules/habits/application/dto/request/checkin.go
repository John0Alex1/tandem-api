package request

// CheckinRequest llega en el body del POST; sin fecha se asume hoy.
type CheckinRequest struct {
	Date string `json:"date" validate:"omitempty,datetime=2006-01-02"`
}

// UndoCheckinRequest llega en la query del DELETE; sin fecha se asume hoy.
type UndoCheckinRequest struct {
	Date string `query:"date" validate:"omitempty,datetime=2006-01-02"`
}
