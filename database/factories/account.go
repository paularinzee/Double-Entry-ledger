package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Account = factory.New(func(fake *factory.Faker) models.Account {
	return models.Account{
		Name:     fake.Name(),
		Currency: "USD",
	}
})
