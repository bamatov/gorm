package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Student struct {
	Name string
	Year int
	gorm.Model
}
type Group struct {
	Name string
	gorm.Model
}

func CreateGroup(db *gorm.DB, name string) error {
	group := Group{
		Name: name,
	}
	result := db.Create(&group)
	if result.Error != nil {
		return result.Error
	}
	fmt.Println("Cтрока создана")
	return nil

}

func CreateStudents(db *gorm.DB, name string, yare int) error {
	student := Student{
		Name: name, Year: 5,
	}
	result := db.Create(&student)
	if result.Error != nil {
		return result.Error
	}
	fmt.Println("Cоздана строка")
	return nil
}

func DeleteStudent(db *gorm.DB, id uint) error {
	result := db.Delete(&Student{}, id)
	fmt.Println("Cтрока удалена")
	return result.Error

}

func GetStudentByID(db *gorm.DB, id uint) (*Student, error) {
	var student Student

	result := db.First(&student, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &student, nil
}

func UpdateStudentName(db *gorm.DB, id uint, newName string) error {
	return db.Model(&Student{}).
		Where("id = ?", id).
		Update("name", newName).Error
}

func main() {
	// 📌 строка подключения
	dsn := "host=localhost user=postgres password=bamatov dbname=postgres port=5432 sslmode=disable"

	// 📌 подключение
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Ошибка подключения:", err)
	}

	// // 📌 миграция (создание таблицы)
	// err = db.AutoMigrate(&Student{})
	// if err != nil {
	// 	log.Fatal("Ошибка миграции:", err)
	// }

	log.Println("Готово! Таблица students создана ✅")
	// 📌 миграция (создание таблицы)
	err = db.AutoMigrate(&Group{})
	if err != nil {
		log.Fatal("Ошибка миграции:", err)
	}

	// CreateGroup(db, "Строка 3")
	// CreateStudents(db, "Cтрока в Students создана", 5)
	// CreateStudents(db, "Cтрока 2", 8)
	// if err := DeleteStudent(db, 4); err != nil {
	// 	fmt.Println(err.Error())
	// }
	// student, err := GetStudentByID(db, 5)
	// if err != nil {
	// 	fmt.Println(err.Error())
	// } else {
	// 	fmt.Println(student)
	// }

	UpdateStudentName(db, 5, "Новое название")
	student, err := GetStudentByID(db, 5)
	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(student)
	}

}
