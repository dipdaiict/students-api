package storage

import "github.com/dipdaiict/students-api/internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudents() ([]types.Student, error)
	GetStudentById(id int64) (types.Student, error)
	UpdateStudentById(id int64, name string, email string, age int) (types.Student, error)
	DeleteStudentById(id int64) error
}
