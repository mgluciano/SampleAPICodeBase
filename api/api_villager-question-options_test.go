package api
// handlers_test.go


import (
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/julienschmidt/httprouter"
    "fmt"
    "regexp"
    "github.com/thevillage/villageplaning/core"
    "encoding/json"
)

/*
  Handler VQO Tests
    //  Handlers for Villager Question Options VQO
    router.GET("/question/villagers", api.HandleGetVQO_ByQuestion)
    router.GET("/question/villager/option", api.HandleGetVQO_ByVillager)
    router.POST("/question/villager/option", api.HandlePostVQO)
    router.POST("/question/villager/options", api.HandlePostMultipleVQOs)
*/



//
// Tests for HandleGetVQO_ByQuestion
func TestHandleGetVQO_ByQuestion(t *testing.T) {
    // Get Valid Auth Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In HandleGetVQO_ByQuestion val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }
    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/question/villagers",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    // villager 1, question 12, option 28
    core.AddVillagersVQO (1,28,"TEST Text")
    core.AddVillagersVQO (1,32,"TEST Text")
    core.AddVillagersVQO (1,31,"TEST Text")

    q.Add("Authorization", token)
    q.Add("question_id", "12")

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetVQO_ByQuestion(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //{"Id":9,"Question":"Age of youth that I'm comfortable helping (select all that apply):","Radio":0,"Required":1}
    expected := regexp.MustCompile(`^\[(\{"Villager"\:\d+,"Question"\:12,"Option"\:\d+,"FreeForm"\:"[^"]*\"\}[,]*)+\]\s*$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Println(rr.Body.String()) }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }
    Deleted := ""
    if valid := validateVQO("12","1","28","TEST Text"); valid == "Success"{
      if valid := validateVQO("12","1","32","TEST Text"); valid == "Success"{
        if valid := validateVQO("12","1","31","TEST Text"); valid == "Success"{
          Deleted = "Success"
        }
      }
    }
    if Deleted!= "Success" {
      t.Errorf("Test VQO Values Not Deleted->%s<-",Deleted)
    }


}
func TestInvalid_OldSession_HandleGetVQO_ByQuestion(t *testing.T) {
  // Set InValid Auth Token
  token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"
  if(Debug =="true"){fmt.Printf("In TestInvalid_OldSession_HandleGetVQO_ByQuestion session=\n->%s<-\n",token) }

  req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/question/villagers",nil)
  if err != nil {
      t.Fatal(err)
      return
  }
  q := req.URL.Query()
  // villager 1, question 12, option 28
  core.AddVillagersVQO (1,28,"TEST Text")
  core.AddVillagersVQO (1,32,"TEST Text")
  core.AddVillagersVQO (1,31,"TEST Text")

  q.Add("Authorization", token)
  q.Add("question_id", "12")

  req.URL.RawQuery = q.Encode()
  if(Debug =="true"){fmt.Println(req.URL.String()) }

  // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
  rr := httptest.NewRecorder()

  handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      HandleGetVQO_ByQuestion(w, r, httprouter.Params{})
  })
  handler.ServeHTTP(rr, req)

  // Check the status code is what we expect.
  if status := rr.Code; status != 400 {
      t.Errorf("handler returned wrong status code: got %v want %v",
          status, http.StatusInternalServerError)
  }

  // Check the response body is what we expect.
  expected := regexp.MustCompile(`^INVALID SESSION\s*$`)
  if !expected.MatchString(rr.Body.String()) {
      t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
          rr.Body.String(), expected)
  }
  // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
  if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
      t.Errorf("content type header does not match: got %v want %v",
          ctype, "*")
  }

  Deleted := ""
  if valid := validateVQO("12","1","28","TEST Text"); valid == "Success"{
    if valid := validateVQO("12","1","32","TEST Text"); valid == "Success"{
      if valid := validateVQO("12","1","31","TEST Text"); valid == "Success"{
        Deleted = "Success"
      }
    }
  }
  if Deleted!= "Success" {
    t.Errorf("Test VQO Values Not Deleted->%s<-",Deleted)
  }

}
func TestInvalid_BadSession_HandleGetVQO_ByQuestion(t *testing.T) {
  // Set InValid Auth Token
  token := "bd0b9d447513e52499e06f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"
  if(Debug =="true"){fmt.Printf("In TestInvalid_BadSession_HandleGetVQO_ByQuestion session=\n->%s<-\n",token) }

  req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/question/villagers",nil)
  if err != nil {
      t.Fatal(err)
      return
  }
  q := req.URL.Query()
  // villager 1, question 12, option 28
  core.AddVillagersVQO (1,28,"TEST Text")
  core.AddVillagersVQO (1,32,"TEST Text")
  core.AddVillagersVQO (1,31,"TEST Text")

  q.Add("Authorization", token)
  q.Add("question_id", "12")

  req.URL.RawQuery = q.Encode()
  if(Debug =="true"){fmt.Println(req.URL.String()) }

  // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
  rr := httptest.NewRecorder()

  handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      HandleGetVQO_ByQuestion(w, r, httprouter.Params{})
  })
  handler.ServeHTTP(rr, req)

  // Check the status code is what we expect.
  if status := rr.Code; status != 400 {
      t.Errorf("handler returned wrong status code: got %v want %v",
          status, http.StatusInternalServerError)
  }

  // Check the response body is what we expect.
  expected := regexp.MustCompile(`^INVALID SESSION\s*$`)
  if !expected.MatchString(rr.Body.String()) {
      t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
          rr.Body.String(), expected)
  }
  // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
  if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
      t.Errorf("content type header does not match: got %v want %v",
          ctype, "*")
  }

  Deleted := ""
  if valid := validateVQO("12","1","28","TEST Text"); valid == "Success"{
    if valid := validateVQO("12","1","32","TEST Text"); valid == "Success"{
      if valid := validateVQO("12","1","31","TEST Text"); valid == "Success"{
        Deleted = "Success"
      }
    }
  }
  if Deleted!= "Success" {
    t.Errorf("Test VQO Values Not Deleted->%s<-",Deleted)
  }

}

// Tests for HandleGetVQO_ByVillager
func TestHandleGetVQO_ByVillager(t *testing.T) {
    // Get Valid Auth Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandleGetVQO_ByVillager val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }
    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/question/villager/option",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    // villager 1, question 12, option 28
    core.AddVillagersVQO (3,28,"TEST Text")
    core.AddVillagersVQO (3,31,"TEST Text")
    core.AddVillagersVQO (3,37,"TEST Text")
    core.AddVillagersVQO (3,40,"TEST Text")

    q.Add("Authorization", token)
    q.Add("villager_id", "3")
    q.Add("question_id", "12")

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetVQO_ByVillager(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //{"Id":9,"Question":"Age of youth that I'm comfortable helping (select all that apply):","Radio":0,"Required":1}
    expected := regexp.MustCompile(`^\[(\{"Villager"\:\d+,"Question"\:12,"Option"\:\d+,"FreeForm"\:"[^"]*\"\}[,]*)+\]\s*$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Println(rr.Body.String()) }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }
    Deleted := ""
    if valid := validateVQO("12","3","28","TEST Text"); valid == "Success"{
      if valid := validateVQO("12","3","31","TEST Text"); valid == "Success"{
        if valid := validateVQO("13","3","37","TEST Text"); valid == "Success"{
          if valid := validateVQO("14","3","40","TEST Text"); valid == "Success"{
            Deleted = "Success"
          }
        }
      }
    }
    if Deleted!= "Success" {
      t.Errorf("Test TestHandleGetVQO_ByVillager Values Not Deleted->%s<-",Deleted)
    }


}
func TestInvalid_OldSession_HandleGetVQO_ByVillager(t *testing.T) {
  // Set InValid Auth Token
  token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"
  if(Debug =="true"){fmt.Printf("In TestInvalid_OldSession_HandleGetVQO_ByVillager session=\n->%s<-\n",token) }

  req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/question/villager/option",nil)
  if err != nil {
      t.Fatal(err)
      return
  }
  q := req.URL.Query()
  // villager 1, question 12, option 28
  core.AddVillagersVQO (1,28,"TEST Text")
  core.AddVillagersVQO (1,31,"TEST Text")
  core.AddVillagersVQO (1,37,"TEST Text")
  core.AddVillagersVQO (1,40,"TEST Text")

  q.Add("Authorization", token)
  q.Add("villager_id", "1")
  q.Add("question_id", "12")

  req.URL.RawQuery = q.Encode()
  if(Debug =="true"){fmt.Println(req.URL.String()) }

  // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
  rr := httptest.NewRecorder()

  handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      HandleGetVQO_ByVillager(w, r, httprouter.Params{})
  })
  handler.ServeHTTP(rr, req)

  // Check the status code is what we expect.
  if status := rr.Code; status != 400 {
      t.Errorf("handler returned wrong status code: got %v want %v",
          status, http.StatusInternalServerError)
  }

  // Check the response body is what we expect.
  expected := regexp.MustCompile(`^INVALID SESSION\s*$`)
  if !expected.MatchString(rr.Body.String()) {
      t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
          rr.Body.String(), expected)
  }
  // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
  if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
      t.Errorf("content type header does not match: got %v want %v",
          ctype, "*")
  }

  Deleted := ""
  if valid := validateVQO("12","1","28","TEST Text"); valid == "Success"{
    if valid := validateVQO("12","1","31","TEST Text"); valid == "Success"{
      if valid := validateVQO("13","1","37","TEST Text"); valid == "Success"{
        if valid := validateVQO("14","1","40","TEST Text"); valid == "Success"{
          Deleted = "Success"
        }
      }
    }
  }
  if Deleted!= "Success" {
    t.Errorf("Test TestInvalid_OldSession_HandleGetVQO_ByVillager Values Not Deleted->%s<-",Deleted)
  }

}
func TestInvalid_BadSession_HandleGetVQO_ByVillager(t *testing.T) {
  // Set InValid Auth Token
  token := "bd0b9d447513e52499e06f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"
  if(Debug =="true"){fmt.Printf("In TestInvalid_BadSession_HandleGetVQO_ByVillager session=\n->%s<-\n",token) }

  req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/question/villager/option",nil)
  if err != nil {
      t.Fatal(err)
      return
  }
  q := req.URL.Query()
  // villager 1, question 12, option 28
  core.AddVillagersVQO (1,28,"TEST Text")
  core.AddVillagersVQO (1,31,"TEST Text")
  core.AddVillagersVQO (1,37,"TEST Text")
  core.AddVillagersVQO (1,40,"TEST Text")

  q.Add("Authorization", token)
  q.Add("villager_id", "1")
  q.Add("question_id", "12")

  req.URL.RawQuery = q.Encode()
  if(Debug =="true"){fmt.Println(req.URL.String()) }

  // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
  rr := httptest.NewRecorder()

  handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      HandleGetVQO_ByVillager(w, r, httprouter.Params{})
  })
  handler.ServeHTTP(rr, req)

  // Check the status code is what we expect.
  if status := rr.Code; status != 400 {
      t.Errorf("handler returned wrong status code: got %v want %v",
          status, http.StatusInternalServerError)
  }

  // Check the response body is what we expect.
  expected := regexp.MustCompile(`^INVALID SESSION\s*$`)
  if !expected.MatchString(rr.Body.String()) {
      t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
          rr.Body.String(), expected)
  }
  // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
  if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
      t.Errorf("content type header does not match: got %v want %v",
          ctype, "*")
  }

  Deleted := ""
  if valid := validateVQO("12","1","28","TEST Text"); valid == "Success"{
    if valid := validateVQO("12","1","31","TEST Text"); valid == "Success"{
      if valid := validateVQO("13","1","37","TEST Text"); valid == "Success"{
        if valid := validateVQO("14","1","40","TEST Text"); valid == "Success"{
          Deleted = "Success"
        }
      }
    }
  }
  if Deleted!= "Success" {
    t.Errorf("Test TestInvalid_BadSession_HandleGetVQO_ByVillager Values Not Deleted->%s<-",Deleted)
  }

}

// Tests for HandlePostVQO
func TestHandlePostVQO(t *testing.T) {
    // Get Valid Auth Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandlePostVQO val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }
    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/question/villager/option",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)
    qid :="12"
    vid :="1"
    oid :="28"
    text := "TEST Text"

    q.Add("villager_id", vid)
    q.Add("question_id", qid)
    q.Add("option_id", oid)
    q.Add("text", text)

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostVQO(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //{"Id":9,"Question":"Age of youth that I'm comfortable helping (select all that apply):","Radio":0,"Required":1}
    expected := regexp.MustCompile(`^$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Println(rr.Body.String()) }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


    if valid := validateVQO(qid,vid,oid,text); valid != "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",valid)
    }
}
func TestInvalid_DuplicateEntry_HandlePostVQO(t *testing.T) {
    // Get Valid Auth Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandlePostVQO val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }
    // Add villager to test invalid Duplicate user
    core.AddVillagersVQO (1,28,"TEST Text")

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/question/villager/option",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)
    qid :="12"
    vid :="1"
    oid :="28"
    text := "TEST Text"

    q.Add("villager_id", vid)
    q.Add("question_id", qid)
    q.Add("option_id", oid)
    q.Add("text", text)

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostVQO(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }

    // Check the response body is what we expect.
    //{"Id":9,"Question":"Age of youth that I'm comfortable helping (select all that apply):","Radio":0,"Required":1}
    expected := regexp.MustCompile(`^Bad Request\s+$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Println(rr.Body.String()) }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


    if valid := validateVQO(qid,vid,oid,text); valid != "Success"{
      t.Errorf("Villager Not Deleted->%s<-",valid)
    }
}
func TestInvalid_OldSession_HandlePostVQO(t *testing.T) {
    // Set Old Token

    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"
    if(Debug =="true"){fmt.Printf("In TestInvalid_BadSession_HandlePostVQO session=\n->%s<-\n",token) }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/question/villager/option",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)
    qid :="12"
    vid :="1"
    oid :="28"
    text := "TEST Text"

    q.Add("villager_id", vid)
    q.Add("question_id", qid)
    q.Add("option_id", oid)
    q.Add("text", text)

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostVQO(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusInternalServerError)
    }

    // Check the response body is what we expect.
    expected := regexp.MustCompile(`^INVALID SESSION\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


    if valid := validateVQO(qid,vid,oid,text); valid == "Success"{
      t.Errorf("Villager Added  In an Invalid Test->%s<-",valid)
    }
}
func TestInvalid_BadSession_HandlePostVQO(t *testing.T) {

  // Set InValid Auth Token
  token := "bd0b9d447513e52499e06f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"
  if(Debug =="true"){fmt.Printf("In TestInvalid_BadSession_HandlePostVQO session=\n->%s<-\n",token) }

  req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/question/villager/option",nil)
  if err != nil {
      t.Fatal(err)
      return
  }
  q := req.URL.Query()
  q.Add("Authorization", token)
  qid :="12"
  vid :="1"
  oid :="28"
  text := "TEST Text"

  q.Add("villager_id", vid)
  q.Add("question_id", qid)
  q.Add("option_id", oid)
  q.Add("text", text)

  req.URL.RawQuery = q.Encode()
  if(Debug =="true"){fmt.Println(req.URL.String()) }

  // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
  rr := httptest.NewRecorder()

  handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      HandlePostVQO(w, r, httprouter.Params{})
  })
  handler.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusInternalServerError)
    }

    // Check the response body is what we expect.
    expected := regexp.MustCompile(`^INVALID SESSION\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


    if valid := validateVQO(qid,vid,oid,text); valid == "Success"{
      t.Errorf("Villager  Added in Invalid Test ->%s<-",valid)
    }
}


func TestHandlePostMultipleVQOs(t *testing.T) {
    // Get Valid Auth Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandlePostMultipleVQOs val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }
    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/question/villager/options",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)

    csrf :=core.GetCSRFToken()
    q.Add("csrftoken", csrf)

    options := `[{"Option":"15","Question":"9","FreeForm":"","Villager":0},{"Option":"21","Question":"10","FreeForm":"","Villager":0},{"Option":"31","Question":"12","FreeForm":"","Villager":0},{"FreeForm":"","Villager":0},{"Option":"73","Question":"18","FreeForm":"Marcial Arts","Villager":0}]`
    q.Add("options_array",options);

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostMultipleVQOs(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //{"Id":9,"Question":"Age of youth that I'm comfortable helping (select all that apply):","Radio":0,"Required":1}
    expected := regexp.MustCompile(`^$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Println(rr.Body.String()) }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }
    if valid := validateMultiVQO("3",options); valid != "Success"{
      t.Errorf("Villager Not Added or Deleted Correctly->%s<-",valid)
    }
}

// Helper Functions
func validateVQO(qid string,vid string,oid string,text string)(string){
  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }

  if(Debug =="true"){fmt.Printf("In validateVQO ->q=%s,v=%s,o=%s,text=%s<-\n",qid,vid,oid,text)}

  rows , err := core.DbR.Query(`SELECT vqo.villager_id, qo.question_id, vqo.option_id, vqo.free_form_answer
       FROM villagelibrary.villager_question_options vqo,villagelibrary.question_options qo
       WHERE vqo.option_id = qo.id AND qo.question_id=? AND vqo.villager_id=?
       AND vqo.option_id =? AND vqo.free_form_answer=?`,qid,vid,oid,text) // ? =
  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Finding New villager_education %v",err)}
   return "Error Finding New villager_question_options"
  }
  defer rows.Close()

  v := ""
  q := "";
  o := "";
  txt := ""

  rows.Next()
  err = rows.Scan(&v,&q,&o,&txt)

  if(Debug =="true"){fmt.Printf("IDs Recieved = ->q=%s,v=%s,o=%s,text=%s<- \n",q,v,o,txt)}
  if (q!=qid || v!=vid ||oid!=o || txt!=text){
    return "Error villager_question_options NOT Found "
  }

  _, err = core.Db.Exec(`DELETE FROM villager_question_options
    WHERE villager_id=?
    AND option_id =? AND free_form_answer=?`,vid,oid,text)
  if err != nil {
    return fmt.Sprintf(`Success in Adding
      Could Not Delete from villager_question_options ->v=%s,o=%s,text=%s<-`,vid,oid,text)
  }


  return "Success"
}
// Helper Functions
func validateMultiVQO(vid string,options string)(string){
  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }
  var vqo []qo
  json.Unmarshal([]byte(options), &vqo)

  for key, _ := range vqo {
    // Each value is an interface{} type, that is type asserted as a string
    if (vqo[key].Option ==""){
      continue
    }
    if(Debug =="true"){
      fmt.Println("in Println Here2",vqo[key].Option,vqo[key].Question,"TEXT:",vqo[key].FreeForm)
    }
    rows , err := core.DbR.Query(`SELECT vqo.villager_id, vqo.option_id, vqo.free_form_answer
         FROM villagelibrary.villager_question_options vqo
         WHERE vqo.villager_id=? AND vqo.option_id =?
          AND vqo.free_form_answer=?`,vid,vqo[key].Option,vqo[key].FreeForm)
        if err != nil {
         if(Debug =="true"){fmt.Printf("Error Finding New villager_education %v",err)}
         return "Error Finding New villager_question_options"
        }
        defer rows.Close()
        v := ""
        o := "";
        txt := ""

        rows.Next()
        err = rows.Scan(&v,&o,&txt)

        if(Debug =="true"){fmt.Printf("IDs Recieved = ->v=%s,o=%s,text=%s<- \n",v,o,txt)}
        if ( v!=vid ||o!=vqo[key].Option || txt!=vqo[key].FreeForm){
          return "Error villager_question_options NOT Found "
        }

        _, err = core.Db.Exec(`DELETE FROM villager_question_options
          WHERE villager_id=?
          AND option_id =? AND free_form_answer=?`,vid,vqo[key].Option,vqo[key].FreeForm)
        if err != nil {
          return fmt.Sprintf(`Success in Adding, Could Not Delete
            from villager_question_options ->v=%s,o=%s,text=%s<-`,vid,vqo[key].Option,vqo[key].FreeForm)
        }
  }
  /*
  rows , err := core.DbR.Query(`SELECT vqo.villager_id, qo.question_id, vqo.option_id, vqo.free_form_answer
       FROM villagelibrary.villager_question_options vqo,villagelibrary.question_options qo
       WHERE vqo.option_id = qo.id AND qo.question_id=? AND vqo.villager_id=?
       AND vqo.option_id =? AND vqo.free_form_answer=?`,qid,vid,oid,text) // ? =

*/

  return "Success"
}
