package entity

// Student represents the student data fetched from the backend API
type Student struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	RollNo    string `json:"roll_no"`
	Class     string `json:"class"`
	Section   string `json:"section"`
	DOB       string `json:"dob"`
	Gender    string `json:"gender"`
	Address   string `json:"address"`
	CreatedAt string `json:"created_at"`
}

// GetFullName returns the full name of the student
func (s *Student) GetFullName() string {
	return s.FirstName + " " + s.LastName
}
