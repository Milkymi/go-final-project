package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func Tasks(limit int) ([]*Task, error) {
	query := `
	SELECT id, date, title, comment, repeat
	FROM scheduler
	ORDER BY date
	LIMIT ?
	`

	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task

	for rows.Next() {
		task := &Task{}
		var id int64
		err := rows.Scan(
			&id,
			&task.Date,
			&task.Title,
			&task.Comment,
			&task.Repeat,
		)
		if err != nil {
			return nil, err
		}

		task.ID = strconv.FormatInt(id, 10)

		tasks = append(tasks, task)
	}

	if tasks == nil {
		return []*Task{}, nil
	}

	return tasks, nil
}

func AddTask(task *Task) (int64, error) {
	query := `
	INSERT INTO scheduler (date, title, comment, repeat)
	VALUES (?, ?, ?, ?)
	`

	res, err := db.Exec(
		query,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}
func GetTask(id string) (*Task, error) {
	Init("scheduler.db")

	query := `
	SELECT id, date, title, comment, repeat
	FROM scheduler
	WHERE id = ?
	`

	row := db.QueryRow(query, id)

	task := &Task{}
	var idInt int64

	err := row.Scan(
		&idInt,
		&task.Date,
		&task.Title,
		&task.Comment,
		&task.Repeat,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("task not found")
	}

	if err != nil {
		return nil, err
	}

	task.ID = strconv.FormatInt(idInt, 10)

	return task, nil
}

func UpdateTask(task *Task) error {
	Init("scheduler.db")

	query := `
	UPDATE scheduler
	SET date = ?, title = ?, comment = ?, repeat = ?
	WHERE id = ?
	`

	idInt, err := strconv.ParseInt(task.ID, 10, 64)
	if err != nil {
		return err
	}

	res, err := db.Exec(
		query,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat,
		idInt,
	)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}
func DeleteTask(id string) error {
	Init("scheduler.db")

	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return err
	}

	query := `DELETE FROM scheduler WHERE id = ?`

	res, err := db.Exec(query, taskID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}
func UpdateTaskDate(id string, date string) error {
	Init("scheduler.db")

	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return err
	}

	query := `UPDATE scheduler SET date = ? WHERE id = ?`

	res, err := db.Exec(query, date, idInt)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}
