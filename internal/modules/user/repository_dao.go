package user

type UserUpdateDAO struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
}
