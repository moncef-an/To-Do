package database

import (
    "github.com/jinzhu/gorm"
)

func Connect(dsn string) (*gorm.DB, error) {
    db, err := gorm.Open("mysql", dsn)
    if err != nil {
        return nil, err
    }
    
    db.DB().SetMaxIdleConns(10)
    db.DB().SetMaxOpenConns(100)
    
    return db, nil
}