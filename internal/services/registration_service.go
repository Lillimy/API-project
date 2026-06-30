package services

import (
	"context"
	"errors"
	"strings"
	"time"

	
	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/structs"

	"cloud.google.com/go/firestore"
)

/*
	RegistrationRepository defined the required repository methods for manageing
	regitrations. 
*/

type RegistrationRepository interface{
	CreateRegistration(ctx context.Context, reg structs.Registration) (string, error)
	GetRegistration(ctx context.Context, id string) (*structs.Registration, error)
	ListRegistrations(ctx context.Context) ([]structs.Registration, error)
	UpdateRegistration(ctx context.Context, id string, reg structs.Registration) error
	DeleteRegistration(ctx context.Context, id string) error
	CountRegistrations(ctx context.Context) (int, error)
}


/*
	RegistrationService contains the business logic for handling registrations.
	It coordinates validation, normalization, repository access and lifecycle events.
*/

type RegistrationService struct {
	repo   RegistrationRepository
	client *firestore.Client
}


/*
	NewRegistrationService creates a new RegistrationService with the given
	repository and Firestore client.
*/

func NewRegistrationService(repo RegistrationRepository, client *firestore.Client) *RegistrationService{
	return &RegistrationService{
		repo: repo,
		client: client,
	}
}



/*
	Create: validates and normalizes the registration data, sets the last change
	timestamp, stores the registration, and triggers a lifecycle event.
	It returns the generated registration ID and the form
*/
func (s *RegistrationService) Create(ctx context.Context, reg structs.Registration) (string, string, error) {
	reg = normalizeRegistration(reg)

	if err := validateRegistration(reg); err != nil{
		return "", "", err
	}

	reg.LastChange = time.Now()
	
	id, err := s.repo.CreateRegistration(ctx, reg)
	if err != nil{
		return "", "", err
	}

	if s.client != nil {


	TriggerLifecycleEvent(ctx, s.client, constants.EventRegister, reg.IsoCode)
	}
	return id, reg.LastChange.Format("20060102 15:04"), nil

}


/*
	Get: retrieves a single registration by ID from the repository.
*/
func (s *RegistrationService) Get(ctx context.Context, id string) (*structs.Registration, error) {
	reg, err := s.repo.GetRegistration(ctx, id)
	if err != nil {
		return nil, err
	}

	reg.ID = id
	return reg, nil
}



/*
	List: returns all registrations stored in the repository.
*/

func (s *RegistrationService) List(ctx context.Context) ([]structs.Registration, error) {
return s.repo.ListRegistrations(ctx)

}


/*
	Replace: validates and normalizes the registration data, updates the last change
	timestamp, replaces the existing registration, and triggers a change event.
*/

func (s *RegistrationService) Replace(ctx context.Context, id string, reg structs.Registration) error {
	reg = normalizeRegistration(reg)

	if err := validateRegistration(reg); err != nil{
		return err
	}

	reg.LastChange = time.Now()

	if err := s.repo.UpdateRegistration(ctx, id, reg); err != nil{
		return err
	}
	if s.client != nil{
	TriggerLifecycleEvent(ctx, s.client, constants.EventChange, reg.IsoCode)
	}
	return nil


}


/*
	Delete: removes a registration by ID and triggers a deletion lifecycle event.
*/

func (s *RegistrationService) Delete(ctx context.Context, id string) error {
	reg, err := s.repo.GetRegistration(ctx, id)

	if err != nil{
		return err
	}

	if err := s.repo.DeleteRegistration(ctx, id); err != nil{
		return err
	}
	if s.client != nil{
	TriggerLifecycleEvent(ctx, s.client, constants.EventDelete, reg.IsoCode)
	}
	return nil
}

	
/*
	Head: returns the total number of registrations stored in the repository.
*/

func (s *RegistrationService) Head(ctx context.Context) (int, error) {
	return s.repo.CountRegistrations(ctx)
}



/*
	validateRegistration: checks that required registration fields are present.
*/

func validateRegistration(reg structs.Registration) error {
	if reg.Country == "" && reg.IsoCode == ""{
		return  errors.New("country or Isocode must be provided!")
	}
	return nil
}


/*
	normalizeRegistration: cleans and standardizes registration input values.
*/

func normalizeRegistration(reg structs.Registration) structs.Registration {
	reg.Country = strings.TrimSpace(reg.Country)
	reg.IsoCode = strings.ToUpper(strings.TrimSpace(reg.IsoCode))
	return reg
}

