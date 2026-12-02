package event

type Level string

const (
	LevelInfo    Level = "info"
	LevelSuccess Level = "success"
	LevelFailure Level = "failure"
)

type Event struct {
	Source     string
	Type       string
	Attributes map[string]string

	Title string
	URL   string
	Text  string
	Level Level
}
