package repository

import (
	"context"
	"errors"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/api/iterator"

	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/structs"
)


/*
	ErrRegistrationNotFound is returned when a requested registration
	does not exist in the data store.
*/
var ErrRegistrationNotFound = errors.New("registration not found")



/*
	FirestoreRegistrationRepository: provides a Firestore-based implementation
	for managing registrations.
*/

type FirestoreRegistrationRepository struct {
	Client *firestore.Client
}


/*
	NewFirestoreRegistrationRepository: creates a new repository instance
	using the provided Firestore client.
*/

func NewFirestoreRegistrationRepository(client *firestore.Client) *FirestoreRegistrationRepository {
	return &FirestoreRegistrationRepository{
		Client: client,
	}
}


/*
	GetRegistration retrieves a single registration document by ID.
	If the document does not exist, ErrRegistrationNotFound is returned.
*/

func (r *FirestoreRegistrationRepository) GetRegistration(ctx context.Context, id string) (*structs.Registration, error) {
	doc, err := r.Client.Collection(constants.CollectionName).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, ErrRegistrationNotFound
		}
		return nil, err
	}

	var reg structs.Registration
	if err := doc.DataTo(&reg); err != nil {
		return nil, err
	}

	return &reg, nil
}



/*
	CreateRegistration: creates a new registration document in Firestore
	with an automatically generated document ID.
*/

func (r *FirestoreRegistrationRepository) CreateRegistration(ctx context.Context, reg structs.Registration)(string, error){
	if r.Client == nil{
		return "", errors.New("firestore client is nil")
	}
	 
	//Adds document to Firestore collection with an ID that was generated
	ref, _, err := r.Client.Collection(constants.CollectionName).Add(ctx, reg)
	if err != nil{
		return "", err
	}
	return ref.ID, nil
}



/*
	ListRegistrations: retrieves all registrations from the Firestore collection.
	Each returned registration includes its document ID.
*/

func (r *FirestoreRegistrationRepository) ListRegistrations(ctx context.Context) ([]structs.Registration, error) {
	if r.Client == nil{
		return nil, errors.New("firestore client is nil")
	}

	iter := r.Client.Collection(constants.CollectionName).Documents(ctx)
		defer iter.Stop()

	var regs []structs.Registration

	for{
		doc, err := iter.Next()
			if errors.Is(err, iterator.Done){
				break
			}
			if err != nil{
				return nil, err
	}
	
	var reg structs.Registration
	if err := doc.DataTo(&reg); err != nil{
		return nil, err
	}
 // Store document ID in the registration struct
	reg.ID = doc.Ref.ID
	regs = append(regs, reg)

}
return regs, nil

}


/*
	UpdateRegistration: replaces the full registration document for the given ID.
	Returns ErrRegistrationNotFound if the document does not exist.
*/

func (r *FirestoreRegistrationRepository) UpdateRegistration(ctx context.Context, id string, reg structs.Registration) error {
	if r.Client == nil{
		return errors.New("firestore client is nil")
	}

	doRef := r.Client.Collection(constants.CollectionName).Doc(id)

	//checks if document exist before updating
	if _, err := doRef.Get(ctx); err != nil{
		return ErrRegistrationNotFound
	}
	
	_, err := doRef.Set(ctx, reg)
	return err
}


/*
	DeleteRegistration: deletes a registration document by ID.
	Returns ErrRegistrationNotFound if the document does not exist.
*/

func (r *FirestoreRegistrationRepository) DeleteRegistration(ctx context.Context, id string) error {
	if r.Client == nil{
		return errors.New("firestore client is nil")
	}

	docRef := r.Client.Collection(constants.CollectionName).Doc(id)
		
		// Checks if document exisits
		if _, err := docRef.Get(ctx); err != nil{
			return ErrRegistrationNotFound
		}

		_, err := docRef.Delete(ctx)
		return err
}



/*
	CountRegistrations counts the number of registration documents
	in the Firestore collection and returns the amount. 
*/

func (r *FirestoreRegistrationRepository) CountRegistrations(ctx context.Context) (int, error) {
	if r.Client == nil {
		return 0, errors.New("firestore client is nil")
	}

	iter := r.Client.Collection(constants.CollectionName).Documents(ctx)
		defer iter.Stop()

		amount := 0

		for{
			_, err := iter.Next()
			if errors.Is(err, iterator.Done){
				break
			}
			if err != nil{
				return 0, err
			}
			amount++
		}
		return amount, nil

}