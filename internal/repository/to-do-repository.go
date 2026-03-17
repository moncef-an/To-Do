package repository

import (
	"github.com/jinzhu/gorm"
	model "github.com/moncef-an/to-do/internal/models"
)

type TodoRepository struct {
    db *gorm.DB
}

func NewTodoRepository(db *gorm.DB) *TodoRepository {
    return &TodoRepository{
        db: db,
    }
}

func (r *TodoRepository) Create(todo *model.Todo) error {
    return r.db.Create(todo).Error
}
func (r *TodoRepository)GetAllbyUser(userId string)([]model.Todo,error){
	var todos []model.Todo
	err:=r.db.Preload("User").Where("user_id = ?", userId).Find(&todos).Error
	return todos,err
}
func (r *TodoRepository) GetByID(id uint) (*model.Todo, error) {
    var todo model.Todo
    err := r.db.Where("id = ?", id).First(&todo).Error
    if err != nil {
        return nil, err
    }
    return &todo, nil
}
func (r *TodoRepository) Update(todo *model.Todo) error {
    return r.db.Save(todo).Error
}
func (r *TodoRepository) Delete(id uint) error {
    return r.db.Delete(&model.Todo{}, id).Error
}