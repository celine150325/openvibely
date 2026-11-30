package learning

type Module struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Level       string `json:"level"`
}

type Lesson struct {
	ID          string `json:"id"`
	ModuleID    string `json:"module_id"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	Exercise    string `json:"exercise"`
	OrderNum    int    `json:"order_num"`
}

type Progress struct {
	UserID     string `json:"user_id"`
	LessonID   string `json:"lesson_id"`
	Completed  bool   `json:"completed"`
}
