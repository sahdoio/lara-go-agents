package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

func CreateUser(ctx context.Context, name, email, password string) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{Name: name, Email: email, Password: hashed}
	if err := model.Create(ctx, &user); err != nil {
		return models.User{}, err
	}

	return user, nil
}

// UpdateUser keeps the current password when password is nil...
func UpdateUser(ctx context.Context, user *models.User, name, email string, password *string) error {
	values := db.Values{"name": name, "email": email}

	if password != nil {
		hashed, err := hash.Make(ctx, *password)
		if err != nil {
			return err
		}

		values["password"] = hashed
	}

	return model.Update(ctx, user, values)
}

func DeleteUser(ctx context.Context, user *models.User) error {
	return model.Delete(ctx, user)
}
