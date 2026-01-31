package repositories

import (
	"database/sql"
	"errors"

	"github.com/piyush/go-gin-gorm-crud/config"
	"github.com/piyush/go-gin-gorm-crud/models"
)

type UserRepository interface {
	Create(user *models.User) (*models.User, error)
	FindAll() ([]models.User, error)
	FindByID(id int) (*models.User, error)
	Update(user *models.User) (*models.User, error)
	Delete(id int) error
	FindByNameAndCity(name, city string) ([]models.User, error)
}

type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

// Create inserts a new user into PostgreSQL
func (r *userRepository) Create(user *models.User) (*models.User, error) {
	query := `
	INSERT INTO users (name, email, city, age, created_at, updated_at)
	VALUES ($1, $2, $3, $4, NOW(), NOW())
	RETURNING id, created_at, updated_at;
	`

	err := config.DB.QueryRow(query, user.Name, user.Email, user.City, user.Age).
		Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// FindAll returns all users
func (r *userRepository) FindAll() ([]models.User, error) {
	query := `
	SELECT id, name, email, city, age, created_at, updated_at
	FROM users
	`

	rows, err := config.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.City, &u.Age, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// FindByID returns a single user by ID
func (r *userRepository) FindByID(id int) (*models.User, error) {
	query := `
	SELECT id, name, email, city, age, created_at, updated_at
	FROM users
	WHERE id = $1
	`

	var u models.User
	err := config.DB.QueryRow(query, id).Scan(&u.ID, &u.Name, &u.Email, &u.City, &u.Age, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &u, nil
}

// Update modifies an existing user
func (r *userRepository) Update(user *models.User) (*models.User, error) {
	query := `
	UPDATE users
	SET name = $1, email = $2, city = $3, age = $4, updated_at = NOW()
	WHERE id = $5
	RETURNING updated_at;
	`

	err := config.DB.QueryRow(query, user.Name, user.Email, user.City, user.Age, user.ID).
		Scan(&user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return user, nil
}

// Delete removes a user by ID
func (r *userRepository) Delete(id int) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := config.DB.Exec(query, id)
	return err
}

// FindByNameAndCity finds users by name and city
func (r *userRepository) FindByNameAndCity(name, city string) ([]models.User, error) {
	query := `
	SELECT id, name, email, city, age, created_at, updated_at
	FROM users
	WHERE name = $1 AND city = $2
	`

	rows, err := config.DB.Query(query, name, city)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.City, &u.Age, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

//package repositories
//
//import (
//	"database/sql"
//	"errors"
//
//	"github.com/piyush/go-gin-gorm-crud/config"
//	"github.com/piyush/go-gin-gorm-crud/models"
//)
//
//type UserRepository interface {
//	Create(user *models.User) (*models.User, error)
//	FindAll() ([]models.User, error)
//	FindByID(id int) (*models.User, error)
//	Update(user *models.User) (*models.User, error)
//	Delete(id int) error
//	FindByNameAndCity(name, city string) ([]models.User, error)
//}
//
//type userRepository struct{}
//
//func NewUserRepository() UserRepository {
//	return &userRepository{}
//}
//
//// Create inserts a new user into the database and returns the created user
//func (r *userRepository) Create(user *models.User) (*models.User, error) {
//	query := `
//	INSERT INTO users (name, email, city, age, created_at, updated_at)
//	VALUES ($1, $2, $3, $4, NOW(), NOW())
//	RETURNING id, created_at, updated_at;
//	`
//
//	err := config.DB.QueryRow(query, user.Name, user.Email, user.City, user.Age).
//		Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
//	if err != nil {
//		return nil, err
//	}
//	return user, nil
//}
//
//// FindAll retrieves all users from the database
//func (r *userRepository) FindAll() ([]models.User, error) {
//	rows, err := config.DB.Query(`
//		SELECT id, name, email, city, age, created_at, updated_at
//		FROM users
//	`)
//	if err != nil {
//		return nil, err
//	}
//	defer rows.Close()
//
//	var users []models.User
//	for rows.Next() {
//		var u models.User
//		err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.City, &u.Age, &u.CreatedAt, &u.UpdatedAt)
//		if err != nil {
//			return nil, err
//		}
//		users = append(users, u)
//	}
//
//	if err := rows.Err(); err != nil {
//		return nil, err
//	}
//
//	return users, nil
//}
//
//// FindByID retrieves a single user by ID
//func (r *userRepository) FindByID(id int) (*models.User, error) {
//	query := `
//	SELECT id, name, email, city, age, created_at, updated_at
//	FROM users
//	WHERE id = $1
//	`
//
//	var u models.User
//	err := config.DB.QueryRow(query, id).Scan(
//		&u.ID, &u.Name, &u.Email, &u.City, &u.Age, &u.CreatedAt, &u.UpdatedAt,
//	)
//	if err != nil {
//		if errors.Is(err, sql.ErrNoRows) {
//			return nil, nil // user not found
//		}
//		return nil, err
//	}
//
//	return &u, nil
//}
//
//// Update modifies an existing user
//func (r *userRepository) Update(user *models.User) (*models.User, error) {
//	query := `
//	UPDATE users
//	SET name = $1, email = $2, city = $3, age = $4, updated_at = NOW()
//	WHERE id = $5
//	RETURNING updated_at;
//	`
//
//	err := config.DB.QueryRow(query, user.Name, user.Email, user.City, user.Age, user.ID).
//		Scan(&user.UpdatedAt)
//	if err != nil {
//		if err == sql.ErrNoRows {
//			return nil, nil // user not found
//		}
//		return nil, err
//	}
//
//	return user, nil
//}
//
//// Delete removes a user by ID
//func (r *userRepository) Delete(id int) error {
//	query := `DELETE FROM users WHERE id = $1`
//	_, err := config.DB.Exec(query, id)
//	return err
//}
//
//// FindByNameAndCity retrieves users matching a name and city
//func (r *userRepository) FindByNameAndCity(name, city string) ([]models.User, error) {
//	query := `
//	SELECT id, name, email, city, age, created_at, updated_at
//	FROM users
//	WHERE name = $1 AND city = $2
//	`
//
//	rows, err := config.DB.Query(query, name, city)
//	if err != nil {
//		return nil, err
//	}
//	defer rows.Close()
//
//	var users []models.User
//	for rows.Next() {
//		var u models.User
//		err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.City, &u.Age, &u.CreatedAt, &u.UpdatedAt)
//		if err != nil {
//			return nil, err
//		}
//		users = append(users, u)
//	}
//
//	if err := rows.Err(); err != nil {
//		return nil, err
//	}
//
//	return users, nil
//}
//
//////package repositories
//////
//////import (
//////	"github.com/piyush/go-gin-gorm-crud/config"
//////	"github.com/piyush/go-gin-gorm-crud/models"
//////)
//////
//////type UserRepository interface {
//////	Create(user *models.User) (*models.User, error)
//////	FindAll() ([]models.User, error)
//////	FindByID(id int) (*models.User, error)
//////	Update(user *models.User) (*models.User, error)
//////	Delete(id int) error
//////
//////	// New custom query method
//////	FindByNameAndCity(name, city string) ([]models.User, error)
//////}
//////
//////type userRepository struct{}
//////
//////func NewUserRepository() UserRepository {
//////	return &userRepository{}
//////}
//////
//////func (r *userRepository) Create(user *models.User) (*models.User, error) {
//////	//if err := config.DB.Create(user).Error; err != nil {
//////	//	return nil, err
//////	//}
//////	err := config.DB.Create(user).Error
//////	if err != nil {
//////		return nil, err
//////	}
//////	return user, nil
//////}
//////
//////func (r *userRepository) FindAll() ([]models.User, error) {
//////	var users []models.User
//////	err := config.DB.Find(&users).Error
//////	return users, err
//////}
//////
//////func (r *userRepository) FindByID(id int) (*models.User, error) {
//////	var user models.User
//////	err := config.DB.First(&user, id).Error
//////	if err != nil {
//////		return nil, err
//////	}
//////	return &user, nil
//////}
//////
//////func (r *userRepository) Update(user *models.User) (*models.User, error) {
//////	if err := config.DB.Save(user).Error; err != nil {
//////		return nil, err
//////	}
//////	return user, nil
//////}
//////
//////func (r *userRepository) Delete(id int) error {
//////	return config.DB.Delete(&models.User{}, id).Error
//////}
//////
//////func (r *userRepository) FindByNameAndCity(name, city string) ([]models.User, error) {
//////	var users []models.User
//////	err := config.DB.
//////		Where("name = ? AND city = ?", name, city).
//////		Find(&users).Error
//////	return users, err
//////}
////
////package repositories
////
////import (
////	"github.com/piyush/go-gin-gorm-crud/config"
////	"github.com/piyush/go-gin-gorm-crud/models"
////)
////
////type UserRepository interface {
////	Create(user *models.User) (*models.User, error)
////	FindAll() ([]models.User, error)
////	FindByID(id int) (*models.User, error)
////	Update(user *models.User) (*models.User, error)
////	Delete(id int) error
////	FindByNameAndCity(name, city string) ([]models.User, error)
////}
////
////type userRepository struct{}
////
////func NewUserRepository() UserRepository {
////	return &userRepository{}
////}
////
////// Create inserts a new user using raw SQL
////func (r *userRepository) Create(user *models.User) (*models.User, error) {
////	query := `
////		INSERT INTO users (name, email, city, age, created_at, updated_at)
////		VALUES (?, ?, ?, ?, NOW(), NOW())
////		RETURNING id, created_at, updated_at
////	`
////	// PostgreSQL: RETURNING clause is supported
////	// MySQL: use LastInsertId() instead
////	err := config.DB.Raw(query, user.Name, user.Email, user.City, user.Age).
////		Scan(user).Error
////	if err != nil {
////		return nil, err
////	}
////	return user, nil
////}
////
////// FindAll returns all users using raw SQL
////func (r *userRepository) FindAll() ([]models.User, error) {
////	var users []models.User
////	query := `SELECT * FROM users`
////	err := config.DB.Raw(query).Scan(&users).Error
////	if err != nil {
////		return nil, err
////	}
////	return users, nil
////}
////
////// FindByID returns a user by ID using raw SQL
////func (r *userRepository) FindByID(id int) (*models.User, error) {
////	var user models.User
////	query := `SELECT * FROM users WHERE id = ?`
////	err := config.DB.Raw(query, id).Scan(&user).Error
////	if err != nil {
////		return nil, err
////	}
////	return &user, nil
////}
////
////// Update modifies a user using raw SQL
////func (r *userRepository) Update(user *models.User) (*models.User, error) {
////	query := `
////		UPDATE users
////		SET name = ?, email = ?, city = ?, age = ?, updated_at = NOW()
////		WHERE id = ?
////	`
////	err := config.DB.Exec(query, user.Name, user.Email, user.City, user.Age, user.ID).Error
////	if err != nil {
////		return nil, err
////	}
////	return user, nil
////}
////
////// Delete removes a user by ID using raw SQL
////func (r *userRepository) Delete(id int) error {
////	query := `DELETE FROM users WHERE id = ?`
////	return config.DB.Exec(query, id).Error
////}
////
////// FindByNameAndCity finds users by name and city using raw SQL
////func (r *userRepository) FindByNameAndCity(name, city string) ([]models.User, error) {
////	var users []models.User
////	query := `SELECT * FROM users WHERE name = ? AND city = ?`
////	err := config.DB.Raw(query, name, city).Scan(&users).Error
////	if err != nil {
////		return nil, err
////	}
////	return users, nil
////}
