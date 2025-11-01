package database

import (
	"context"
	"errors"
	"microservice/internal/dberrors"
	"microservice/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (c Client) GetAllCustomers(ctx context.Context) ([]models.Customer, error) {
	var customers []models.Customer
	result := c.DB.WithContext(ctx).Find(&customers)
	if result.Error != nil {
		return nil, result.Error
	}
	return customers, nil
}

func (c Client) CreateCustomer(ctx context.Context, customer *models.Customer) (*models.Customer, error) {
	customer.CustomerId = uuid.NewString()
	result := c.DB.WithContext(ctx).Create(&customer)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
			return nil, &dberrors.ConflictError{}
		}
		return nil, result.Error
	}
	return customer, nil
}

func (c Client) GetOneCustomer(ctx context.Context, id string) (*models.Customer, error) {
	customer := &models.Customer{}
	result := c.DB.WithContext(ctx).Where(&models.Customer{CustomerId: id}).First(&customer)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, &dberrors.NotFound{
				ID:     id,
				Entity: "customer",
			}
		}
		return nil, result.Error
	}
	return customer, nil
}

func (c Client) UpdateCustomer(ctx context.Context, customer *models.Customer) (*models.Customer, error) {
	result := c.DB.WithContext(ctx).Clauses(clause.Returning{}).Where(&models.Customer{
		CustomerId: customer.CustomerId,
	}).Updates(&models.Customer{
		FirstName: customer.FirstName,
		LastName:  customer.LastName,
		Address:   customer.Address,
		Email:     customer.Email,
		Phone:     customer.Phone,
	})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, &dberrors.NotFound{
			ID:     customer.CustomerId,
			Entity: "customer",
		}
	}
	return customer, nil
}

func (c Client) DeleteCustomer(ctx context.Context, id string) error {
	result := c.DB.WithContext(ctx).Delete(&models.Customer{CustomerId: id})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return &dberrors.NotFound{
			ID:     id,
			Entity: "customer",
		}
	}
	return nil
}
