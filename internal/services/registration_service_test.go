package services

import (
	"assignment-2/internal/utility/structs"
	"context"
	"testing"

	//"cloud.google.com/go/firestore"
)


type fakeRegRepo struct{}


func (f *fakeRegRepo) CreateRegistration(ctx context.Context, reg structs.Registration)(string, error){
	return "abcd", nil
}

func (f *fakeRegRepo) GetRegistration(ctx context.Context, id string)(*structs.Registration, error){
	return &structs.Registration{
		Country: "Norway",
		IsoCode: "NO",
	}, nil
}

func (f *fakeRegRepo) ListRegistrations(ctx context.Context)([]structs.Registration, error){
	return []structs.Registration{
	{	ID: "1", 
		Country: "Norway",
		IsoCode: "NO",
	},
	}, nil
}

func (f *fakeRegRepo) UpdateRegistration(ctx context.Context, id string, reg structs.Registration)error{
	return nil
}

func (f *fakeRegRepo) DeleteRegistration(ctx context.Context, id string) error {
	return nil
}

func (f *fakeRegRepo) CountRegistrations(ctx context.Context) (int, error) {
	return 7, nil //??
}

func TestCreate(t *testing.T){
	c_test := NewRegistrationService(&fakeRegRepo{}, nil)

	id, _, err := c_test.Create(context.Background(), structs.Registration{
		Country: "Norway",
		IsoCode: "NO",
	})

if err != nil{
	t.Fatal(err)
}

if id != "abcd"{
	t.Fatalf("Expected value from id was abcd and got %s", id)
}


}


func TestCreateValidationfail(t *testing.T){
	v_test := NewRegistrationService(&fakeRegRepo{}, nil)

	_, _, err := v_test.Create(context.Background(), structs.Registration{
		Country: "",
		IsoCode: "",
	})
		if err == nil{
			t.Fatal("Exptected validation error")
		}
	}


func TestGet(t *testing.T){
	g_test := NewRegistrationService(&fakeRegRepo{}, nil)

	reg, err := g_test.Get(context.Background(), "55")

	if err != nil{
		t.Fatal(err)
	}

	if reg.ID != "55"{
		t.Fatalf("Expected value was 55 and got %s", reg.ID)
}
	
}


func TestList(t *testing.T) {
	l_test := NewRegistrationService(&fakeRegRepo{}, nil)

	list, err := l_test.List(context.Background())

	if err != nil {
		t.Fatal(err)
	}

	if len(list) != 1 {
		t.Fatal("expected 1 record")
	}
}

func TestReplace(t *testing.T) {
	r_test := NewRegistrationService(&fakeRegRepo{}, nil)

	err := r_test.Replace(context.Background(), "1", structs.Registration{
		Country: "Sweden",
		IsoCode: "SE",
	})

	if err != nil {
		t.Fatal(err)
	}
}

func TestDelete(t *testing.T) {
	d_test := NewRegistrationService(&fakeRegRepo{}, nil)

	err := d_test.Delete(context.Background(), "1")

	if err != nil {
		t.Fatal(err)
	}
}

func TestHead(t *testing.T) {
	h_test := NewRegistrationService(&fakeRegRepo{}, nil)

	amount, err := h_test.Head(context.Background())

	if err != nil {
		t.Fatal(err)
	}

	if amount != 7 {
		t.Fatalf("expected 7 got %d", amount)
	}
}

func TestNormalizeAndTime(t *testing.T) {
	s := NewRegistrationService(&fakeRegRepo{}, nil)

	id, _, err := s.Create(context.Background(), structs.Registration{
		Country: "  norway  ",
		IsoCode: "no",
	})

	if err != nil {
		t.Fatal(err)
	}

	if id != "abcd" {
		t.Fatal("unexpected id")
	}
}