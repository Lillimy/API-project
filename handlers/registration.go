package handlers

import (

	"assignment-2/internal/utility/structs"
	"assignment-2/internal/repository"
	"assignment-2/internal/utility/response"


	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

)

/*
	Main handler entry point for all registration endpoints
*/
func (h *Handler) RegistrationHandler(w http.ResponseWriter, r *http.Request) {
	if h.RegistrationService == nil{
		log.Println("Registrasion handler called without being config regitration service")
		response.WriteError(w, http.StatusInternalServerError, "Registrasion service not configured")
		return
	}
	switch r.Method{
	case http.MethodGet:
		id := r.PathValue("id")
		if id == ""{
			h.handlerListRegistration(w, r)
		}else{
			h.handlerGetRegistration(w, r)
		}
	case http.MethodPost:
		h.handleAddRegistration(w, r)
	case http.MethodPut:
		h.handleAlterRegistration(w, r)
	case http.MethodDelete:
		h.handleDeleteregistration(w, r)
	case http.MethodHead:
		h.handleHeadRegistrations(w,r)

	default:
		response.WriteError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

/*
	
	GET: Handler either GET a single registration identified {id}.
	Returns 200 on succession.
*/
func (h *Handler) handlerGetRegistration(w http.ResponseWriter, r *http.Request) {
	log.Printf("Recevied %s request", r.Method)
	id := r.PathValue("id")
	if id == ""{
		response.WriteError(w, http.StatusBadRequest, "Missing id for registration")
		return
	}

	reg, err := h.RegistrationService.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrRegistrationNotFound) {
			response.WriteError(w, http.StatusNotFound, "registration is not found, try agian")
			return
		}
		response.WriteError(w, http.StatusInternalServerError, "failed to get registration")
		return
	}

	response.WriteJSON(w, http.StatusOK, reg)

}


/*
	GET: handles GET requests without an ID and returns all
	registrations stored in the system.
	Returns 200 on succession.
*/

func (h *Handler)handlerListRegistration(w http.ResponseWriter, r *http.Request){
	log.Printf("Recevied %s request", r.Method)
	regs, err := h.RegistrationService.List(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "failed to retrieve registrations")
		return
	}

	response.WriteJSON(w, http.StatusOK, regs)
}



/*
	POST: Handler creates a new registration in Firestore and returns 
	last chancge time and unique ID. 
	Returns 201 on succession
*/
func (h *Handler) handleAddRegistration(w http.ResponseWriter, r *http.Request) {
	log.Printf("Recevied %s request", r.Method)
	defer r.Body.Close()

	
	var req structs.Registration
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil{
		response.WriteError(w, http.StatusBadRequest,  "Invalid JSON payload",)
		return
}



id, lastChange, err := h.RegistrationService.Create(r.Context(), req)
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}



response.WriteJSON(w, http.StatusCreated, map[string]interface{}{
	"id": id,
	"lastChange": lastChange,
})



}

/*
	PUT: Replaces the full configuration for givien ID. Last change time will
	be updates.
	Returns 200 on succession.
*/

func (h *Handler) handleAlterRegistration(w http.ResponseWriter, r *http.Request) {
	log.Printf("Recevied %s request", r.Method)
	defer r.Body.Close()

	id := r.PathValue("id")

	if id == ""{
		log.Printf("Failed on adding {id}")
		response.WriteError(w, http.StatusBadRequest, "Missing id, try agian")
		return
	} 

	var req structs.Registration
	if err := json.NewDecoder(r.Body).Decode(&req);
	err != nil{
		log.Printf("Invalid JSON payload")
		response.WriteError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	if err := h.RegistrationService.Replace(r.Context(), id, req); err != nil {
		if errors.Is(err, repository.ErrRegistrationNotFound) {
			response.WriteError(w, http.StatusNotFound, "registration not found")
			return
		}
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)

}

/*
	DELETE: Handler that deletes a spesific document when an id is 
	written.
	Returns 204 OK on succession.
*/
func (h *Handler) handleDeleteregistration(w http.ResponseWriter, r *http.Request) {
	log.Printf("Recevied %s request", r.Method)

	id := r.PathValue("id")
	if id == "" {
		response.WriteError(w, http.StatusBadRequest, "missing id")
		return
	}

	if err := h.RegistrationService.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrRegistrationNotFound) {
			response.WriteError(w, http.StatusNotFound, "registration not found")
			return
		}
		response.WriteError(w, http.StatusInternalServerError, "failed to delete registration")
		return
	}

	w.WriteHeader(http.StatusNoContent)

	}


	/*
		HEAD: Requests and returns total amount registration in headers only, no body
		Returns 200 on succession
	*/
	func (h *Handler) handleHeadRegistrations(w http.ResponseWriter, r *http.Request) {
		log.Printf("Recevied %s request", r.Method)
	count, err := h.RegistrationService.Head(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "failed to retrieve registrations metadata")
		return
	}

	w.Header().Set("X-Registration-Count", strconv.Itoa(count))
	w.WriteHeader(http.StatusOK)

}