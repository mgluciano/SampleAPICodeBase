package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
)

type Contact struct {
	FirstName string
	LastName string
	Email string
	Mobile string
	OptOut int64
}

func ListContacts() ([]*Contact, error) {
	Connect(DbR)

	rows, err := DbR.Query(`SELECT v.first_name, v.last_name, v.email, v.mobile, IFNULL(ep.opt_out, 0) opt_out
	FROM villager v
	JOIN email_preferences ep ON (v.email=ep.email)
	WHERE ep.verified = 2`)

	if err != nil {
		log.Printf("ListContacts Error in SELECT %v", err)
		return nil, err
	}
	defer rows.Close()

	contacts := make([]*Contact, 0)
	for rows.Next() {
		c := new(Contact)
		err := rows.Scan(&c.FirstName, &c.LastName, &c.Email, &c.Mobile, &c.OptOut)
		if err != nil {
			log.Printf("ListContacts: Could not scan row %v", err)
			return nil, err
		}
		contacts = append(contacts, c)
	}

	return contacts, nil
}

func SyncMailingList() {
	contacts, err := ListContacts()
	if err != nil {
		log.Fatal("Could not get contact list")
		return
	}

	optInContacts := make([]*Contact, 0)
	optOutContacts := make([]*Contact, 0)
	for _, contact := range contacts {
		if contact.OptOut == 1 {
			log.Println("OptOut:", contact.Email)
			optOutContacts = append(optOutContacts, contact)
		} else {
			log.Println("Valid:", contact.Email)
			optInContacts = append(optInContacts, contact)
		}
	}
	if len(optInContacts) > 0 {
		AddContactsToMailinList(optInContacts)	
	}
	if len(optOutContacts) > 0 {
		DeleteContactsFromMailinList(optOutContacts)	
	}
}

func AddContactsToMailinList(contacts []*Contact) {
	/*
	{
		"id": {{TYMTIX_MAIL_LIST_ID}},
		"emails": [
			{
				"email": "mobile+vt3@tymtix.com",
				"variables": {
					"Phone": "1134567890",
					"Last Name": "Last",
					"First Name": "User Three"
				}
			}
		]
	}
	*/

	mailing_list_id := os.Getenv("SENDPULSE_MAILING_LIST_ID")
	if mailing_list_id == "" {
		log.Println("ERROR: SENDPULSE_MAILING_LIST_ID not set")
		return
	}
	
	emails := make([]map[string]interface{}, 0)
	for _, contact := range contacts {
		variables := map[string]string{
			"First Name": contact.FirstName,
			"Last Name": contact.LastName,
			"Phone": contact.Mobile,
		}
		emails = append(emails, map[string]interface{}{
			"email": contact.Email,
			"variables": variables,
		})
	}

	data := map[string]interface{}{
		"id": mailing_list_id,
		"emails": emails,
	}

	jsonBody, err := json.Marshal(data)
	if err != nil {
		log.Printf("AddContactsToMailinList: Could not convert to JSON: %v\n", err)
	}
	if Debug == "true" {
		log.Printf("AddContactsToMailinList API Data: %s", string(jsonBody))
	}
	token, err := GetToken()
	if err!= nil {
		log.Printf("AddContactsToMailinList Could not get token: %s\n", err.Error())
		return
	}

	url := "https://api.sendpulse.com/addressbooks/"+mailing_list_id+"/emails"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Printf("ERROR: AddContactsToMailinList NewRequest Failed. %v\n", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	response, err := client.Do(req)
	if err != nil {
		log.Printf("ERROR: AddContactsToMailinList API Failed. %v\n", err)
		return
	}
	var result map[string]interface{}
	json.NewDecoder(response.Body).Decode(&result)
	log.Printf("AddContactsToMailinList: SendPulse API Response. %v\n", result)
}

func DeleteContactsFromMailinList(contacts []*Contact) {
	mailing_list_id := os.Getenv("SENDPULSE_MAILING_LIST_ID")
	if mailing_list_id == "" {
		log.Println("ERROR: SENDPULSE_MAILING_LIST_ID not set")
		return
	}
	
	emails := make([]string, 0)
	for _, contact := range contacts {
		emails = append(emails, contact.Email)
	}

	data := map[string]interface{}{
		"id": mailing_list_id,
		"emails": emails,
	}

	jsonBody, err := json.Marshal(data)
	if err != nil {
		log.Printf("DeleteContactsFromMailinList: Could not convert to JSON: %v\n", err)
	}
	if Debug == "true" {
		log.Printf("DeleteContactsFromMailinList API Data: %s", string(jsonBody))
	}
	token, err := GetToken()
	if err!= nil {
		log.Printf("DeleteContactsFromMailinList Could not get token: %s\n", err.Error())
		return
	}

	url := "https://api.sendpulse.com/addressbooks/"+mailing_list_id+"/emails"
	req, err := http.NewRequest("DELETE", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Printf("ERROR: DeleteContactsFromMailinList NewRequest Failed. %v\n", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	response, err := client.Do(req)
	if err != nil {
		log.Printf("ERROR: DeleteContactsFromMailinList API Failed. %v\n", err)
		return
	}
	var result map[string]interface{}
	json.NewDecoder(response.Body).Decode(&result)
	log.Printf("DeleteContactsFromMailinList: SendPulse API Response. %v\n", result)
}

func GetToken() (string, error)  {
	auth_url := "https://api.sendpulse.com/oauth/access_token"
	formData := url.Values{
		"grant_type": {"client_credentials"},
		"client_id": {os.Getenv("SENDPULSE_CLIENT_ID")},
		"client_secret": {os.Getenv("SENDPULSE_CLIENT_SECRET")},
	}
	resp, err := http.PostForm(auth_url, formData)
	if err != nil {
		log.Printf("ERROR: Cannot get SendPulse token. %v\n", err)
		return "", err
	}
	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	return fmt.Sprintf("%v", result["access_token"]), err
}