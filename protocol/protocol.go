package protocol

const (
	TypeRegister       = "register"
	TypeGroupMsg       = "group_msg"
	TypePrivateMsg     = "private_msg"
	TypeHistoryRequest = "history_request"

	TypeRegisterOK = "register_ok"
	TypeUserList   = "user_list"
	TypeHistory    = "history"
	TypeError      = "error"
)

type User struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Online bool   `json:"online"`
}

type Message struct {
	Type     string `json:"type"`
	From     string `json:"from"`
	FromName string `json:"fromName"`
	To       string `json:"to,omitempty"`
	Text     string `json:"text"`
	Ts       string `json:"ts"`
}

type Msg struct {
	Type string `json:"type"`

	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`

	UserID string `json:"userID,omitempty"`

	From     string `json:"from,omitempty"`
	FromName string `json:"fromName,omitempty"`
	To       string `json:"to,omitempty"`
	Text     string `json:"text,omitempty"`
	Ts       string `json:"ts,omitempty"`

	Users []User `json:"users,omitempty"`

	Chat     string    `json:"chat,omitempty"`
	Peer     string    `json:"peer,omitempty"`
	Messages []Message `json:"messages,omitempty"`

	Message string `json:"message,omitempty"`
}
