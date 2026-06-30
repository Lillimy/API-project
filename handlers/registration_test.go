package handlers
import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"assignment-2/internal/utility/structs"

)

// fakeRegistrationService is a mock implementation of the registration service
type fakeRegistrationService struct{}

// Create simulates creating a registration
func (f *fakeRegistrationService) Create(ctx context.Context, reg structs.Registration) (string, string, error) {
	return "abc123", "20250301 09:15", nil
}

// Get simulates fetching a single registration by ID.
func (f *fakeRegistrationService) Get(ctx context.Context, id string) (*structs.Registration, error) {
	return &structs.Registration{
		ID: id,
		Country: "Norway",
		IsoCode: "NO",
	}, nil
}

// List simulates fetching all registrations.
func (f *fakeRegistrationService) List(ctx context.Context) ([]structs.Registration, error) {
	return []structs.Registration{
		{ID: "1", Country: "Norway", IsoCode: "NO"},
	}, nil
}

// Replace simulates updating an existing registration.
func (f *fakeRegistrationService) Replace(ctx context.Context, id string, reg structs.Registration) error {
	return nil
}

// Delete simulates deleting a registration by ID
func (f *fakeRegistrationService) Delete(ctx context.Context, id string) error {
	return nil
}

// Head simulates counting registrations
func (f *fakeRegistrationService) Head(ctx context.Context) (int, error) {
	return 1, nil
}


/*	TestRegistrationHandler tests the RegistrationHandler using multiple HTTP methods
	and scenarios.
*/
func TestRegistrationHandler(t *testing.T) {
	handler:= &Handler{
		RegistrationService: &fakeRegistrationService{},
	}

	tests := []struct{
		name	string
		method	string
		path 	string
		body	interface{}
		want int
		setID 	bool
	}{
	{	name: "GET all registration",
		method: http.MethodGet,
		path: "/envdash/v1/registrations/",
		want: http.StatusOK,
	},
	{
		name: "POST valid registration",
		method: http.MethodPost,
		path: "/envdash/v1/registrations/",
		body: map[string]interface{}{ 
			"country": "Norway", 
			"isoCode": "NO", },
		want: http.StatusCreated,
	},
	{
			name:       "POST invalid JSON",
			method:     http.MethodPost,
			path:       "/envdash/v1/registrations/",
			body:       "{invalid-json",
			want: http.StatusBadRequest,
		},
	{
		name:	"PUT valid registration",
		method:	http.MethodPut,
		path: 	"/envdash/v1/registrations/123",
		body: map[string]interface{}{ 
			"country": "Sweden", 
			"isoCode": "SE", },
		want: http.StatusOK,
		setID: true,
	},

	{
			name:       "PUT missing id",
			method:     http.MethodPut,
			path:       "/envdash/v1/registrations/",
			want: http.StatusBadRequest,
		},

	{
			name:   "DELETE registration",
			method: http.MethodDelete,
			path:   "/envdash/v1/registrations/123",
			want:   http.StatusNoContent,
			setID: true,
		},
		{
			name:       "DELETE missing id",
			method:     http.MethodDelete,
			path:       "/envdash/v1/registrations/",
			want: http.StatusBadRequest,
		},
	{
			name:   "HEAD registrations",
			method: http.MethodHead,
			path:   "/envdash/v1/registrations/",
			want:   http.StatusOK,
		},

	}

	// Execute each test case
	for _,tt := range tests{
		t.Run(tt.name, func(t *testing.T){
			var body bytes.Buffer
			switch testv := tt.body.(type){
			case string:
				body = *bytes.NewBufferString(testv)
			case map[string]interface{}:
				_ = json.NewEncoder(&body).Encode(testv)
			}
			

			req := httptest.NewRequest(tt.method, tt.path, &body)

			if tt.setID{
				req.SetPathValue("id", "123")
			}

			res := httptest.NewRecorder()

			handler.RegistrationHandler(res, req)

			if res.Code != tt.want{
				t.Fatalf("Excpected %d git %d", tt.want, res.Code)
			}
		})
	}


}





