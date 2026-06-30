package repository

import (
	"context"
	"testing"

	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/structs"
)

/*
	setupRepo: initializes a Firestore test repository with a clean test database.
    and each test runs in isolation and cleans up after execution.
*/
func setupRepo(t *testing.T)(*FirestoreRegistrationRepository, context.Context){
	t.Helper()
	//Creates Firestore test client
	client := setupFirestoreTestClient(t)
	//Cleanup after test finishes
	t.Cleanup(func() {
		_ = client.Close()
		cleanupCollection(t, client, constants.CollectionName)
	})
	repo := NewFirestoreRegistrationRepository(client)
	return repo, context.Background()
}


/*
	TestCreateRegistration: tests that a new registration is created successfully
	and that Firestore returns a generated document ID.
*/
func TestCreateRegistration(t *testing.T) {
	repo, ctx := setupRepo(t)

	id, err := repo.CreateRegistration(ctx, structs.Registration{
		Country: "Norway",
		IsoCode: "NO",
	})

	if err != nil {
		t.Fatal(err)
	}

	if id == "" {
		t.Fatal("expected generated document id")
	}
}

/* 
	TestGetRegistration: tests that a stored registration can be retrieved correctly.
*/
func TestGetRegistration(t *testing.T) {
	repo, ctx := setupRepo(t)

	//Test data planted
	id, _ := repo.CreateRegistration(ctx, structs.Registration{
		Country: "Sweden",
		IsoCode: "SE",
	})

	//Fech from repository
	reg, err := repo.GetRegistration(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	if reg.Country != "Sweden" {
		t.Fatalf("expected Sweden got %s", reg.Country)
	}
}

/*
	TestUpdateRegistration: tests that an existing registration can be updated.
*/
func TestUpdateRegistration(t *testing.T) {
	repo, ctx := setupRepo(t)

	id, _ := repo.CreateRegistration(ctx, structs.Registration{
		Country: "Denmark",
		IsoCode: "DK",
	})

	err := repo.UpdateRegistration(ctx, id, structs.Registration{
		Country: "Iceland",
		IsoCode: "IS",
	})

	if err != nil {
		t.Fatal(err)
	}
}
/*
	TestDeleteRegistration: tests that a registration can be deleted
*/
func TestDeleteRegistration(t *testing.T) {
	repo, ctx := setupRepo(t)

	id, _ := repo.CreateRegistration(ctx, structs.Registration{
		Country: "France",
		IsoCode: "FR",
	})

	err := repo.DeleteRegistration(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
}

/*
	TestListRegistrations: test that multiple registrations can be listed.
*/
func TestListRegistrations(t *testing.T) {
	repo, ctx := setupRepo(t)

	_, _ = repo.CreateRegistration(ctx, structs.Registration{
		Country: "Norway",
		IsoCode: "NO",
	})

	list, err := repo.ListRegistrations(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if len(list) == 0 {
		t.Fatal("expected results")
	}
}

/*
	TestCountRegistrations: test that the repository correctly counts.
*/
func TestCountRegistrations(t *testing.T) {
	repo, ctx := setupRepo(t)

	_, _ = repo.CreateRegistration(ctx, structs.Registration{
		Country: "Norway",
		IsoCode: "NO",
	})

	count, err := repo.CountRegistrations(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if count == 0 {
		t.Fatal("expected > 0")
	}
}

/*
	TestGetRegistration_FullStruct: test that Firestore correctly stores and retrieves
 	full struct data. 
*/
func TestGetRegistration_FullStruct(t *testing.T) {
	repo, ctx := setupRepo(t)

	//Creates full registration object
	id, err := repo.CreateRegistration(ctx, structs.Registration{
		Country: "Norway",
		IsoCode: "NO",
		Features: structs.Features{
			Temperature:      true,
			Precipitation:    true,
			AirQuality:       true,
			Capital:          true,
			Coordinates:      true,
			Population:       true,
			Area:             true,
			TargetCurrencies: []string{"EUR", "USD", "SEK"},
		},
	})

	if err != nil {
		t.Fatal(err)
	}

	reg, err := repo.GetRegistration(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	//Verifying
	if reg.Country != "Norway" {
		t.Fatalf("expected Norway wanted %s", reg.Country)
	}

	if reg.IsoCode != "NO" {
		t.Fatalf("expected NO wanted %s", reg.IsoCode)
	}

	if !reg.Features.Temperature {
		t.Fatal("expected temperature true")
	}

	if !reg.Features.Capital {
		t.Fatal("expected capital true")
	}

	if len(reg.Features.TargetCurrencies) != 3 {
		t.Fatalf("expected 3 target currencies got %d",
			len(reg.Features.TargetCurrencies))
	}

	if reg.Features.TargetCurrencies[0] != "EUR" {
		t.Fatal("expected EUR as first currency")
	}
}
