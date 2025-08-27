package api
import (
    "fmt"
    "github.com/julienschmidt/httprouter"
//    "net/http"
    "log"
    "strconv"
    "encoding/json"
    "net/http"
    "strings"
    "github.com/thevillage/villageplaning/core"

)

func HandleGetVillagers(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug=="true"){fmt.Print("in HandleGetVillagers")}

  r.ParseForm()
  session   := r.FormValue("Authorization")


  if(Debug=="true"){fmt.Printf("in HandleGetVillagers session=%s\n",session)}

  _, val := core.CheckAuth(session)
  if(val){

    gens, err := core.GetVillager()
    if err != nil {
      if(Debug=="true"){fmt.Printf("in HandleGetVillagers ERROR Check Session =%v\n",err)}
      http.Error(w, http.StatusText(500), 500)
      return
    }

    jobj,err := json.Marshal(gens)
    fmt.Fprintf(w,"%s",jobj)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION",)
  }

}

func HandleGetVillager(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug=="true"){fmt.Print("in HandleGetVillager")}

  r.ParseForm()
  session   := r.FormValue("Authorization")
  csrf := r.FormValue("csrftoken")


  if(Debug=="true"){fmt.Printf("in HandleGetVillager session=%s\n",session)}

  user, val := core.CheckLogin(session)
  if(val && (core.CheckCSRFToken(csrf,false)||(true) ) ) {

    vid:=fmt.Sprintf("%d",user.VillagerID)
    if(Debug=="true"){fmt.Printf("Using Session user %s for %v\n",vid,user)}
    usr, err := core.GetOneVillager(vid)

    if err != nil {
      if(Debug=="true"){fmt.Printf("in HandleGetVillager ERROR Check Session =%v\n",err)}
      http.Error(w, http.StatusText(500), 500)
      return
    }

    jobj,err := json.Marshal(usr)
    fmt.Fprintf(w,"%s",jobj)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION",val)
  }

}


func HandleRegVillager(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Expose-Headers", "Authorization, Content-Length, Content-Type, Date")

    var data core.RegVillagerData

    err := json.NewDecoder(r.Body).Decode(&data)
    if err != nil {
      log.Printf("Could not read villager registration data %v\n", err)
      http.Error(w, err.Error(), http.StatusBadRequest)
      return
    }
    vil := new(core.Villager)
    vil.LastName  = RemoveSpaces(data.LastName)
    vil.FirstName = RemoveSpaces(data.FirstName)
    vil.Email     = RemoveSpaces(data.Email)
    vil.Zip       = RemoveSpaces(data.Zip)
    vil.Mobile    = RemoveSpaces(data.Mobile)
    
    dob := RemoveSpaces(data.DOB)
    if (len(dob) > 0) {
      vil.DOB = dob
    }
    vil.ProfileId = data.ProfileId
    
    sponsor := new(core.RegVillagerSponsor)
    sponsor.SponsorName            = RemoveSpaces(data.SponsorName)
    sponsor.SponsorEmail           = RemoveSpaces(data.SponsorEmail)
    sponsor.SponsorMobile          = RemoveSpaces(data.SponsorMobile)
    sponsor.SponsorRelationship    = RemoveSpaces(data.SponsorRelationship)

    qanswers      := data.QuestionAnswers

    if(Debug=="true"){
      log.Printf( "In HandleRegVillager, %s!ph=%s\n", data.Email, data.Mobile)
    }

    csrf := data.Csrftoken
    if(Debug=="true"){
      log.Printf("csrf vil %s\n",csrf)
    }

    vil2, _ := json.Marshal(vil)
    if(Debug=="true"){
      fmt.Printf("Marshaled vil %s\n", vil2)
    }

    if(core.CheckCSRFToken(csrf,false)||(true)){
      _, err := core.RegVillager(vil, qanswers, sponsor)
      if err != nil {
        if(Debug=="true"){
          fmt.Println( "core.AddVillager Error",err)
        }
        err_str :=fmt.Sprintf("%s",err)
        if strings.Contains(err_str, "email_UNIQUE") {
          if(Debug=="true"){
            fmt.Println( "Email Address Already Used")
          }
          w.WriteHeader(400)
        }else{
          if(Debug=="true"){
            fmt.Println( "Other DB Issue")
          }
          w.WriteHeader(401)
        }
      }else {
        core.CheckCSRFToken(csrf,true)
        if(Debug=="true"){
          fmt.Printf( "Added %s\n",vil.Email)
        }
        w.WriteHeader(200)
      }

    }else{
      if(Debug=="true"){
        fmt.Println( "Bad CheckCSRFToken")
      }
      w.WriteHeader(400)

    }

}
//router.POST("/update_villager", api.HandleUpdateVillager)
func HandleUpdateVillager(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Expose-Headers", "Authorization, Content-Length, Date")

    if(Debug=="true"){
      log.Printf( "In HandlePostVillager, %s!ph=%s\n", r.FormValue("email"),r.FormValue("mobile"))
    }
    vil := new(core.Villager)
    vil.LastName  = RemoveSpaces(r.FormValue("last"))
    vil.FirstName = RemoveSpaces(r.FormValue("first"))
    vil.Email     = RemoveSpaces(r.FormValue("email"))
    vil.Address    = RemoveSpaces(r.FormValue("address"))
    vil.State     = RemoveSpaces(r.FormValue("state"))
    vil.City      = RemoveSpaces(r.FormValue("city"))
    vil.County    = RemoveSpaces(r.FormValue("county"))
    vil.Zip       = RemoveSpaces(r.FormValue("zip"))
    vil.Gender, _ = strconv.ParseInt(r.FormValue("gender"),10,0)
    vil.DOB       = RemoveSpaces(r.FormValue("dob"))
    vil.Mobile    = RemoveSpaces(r.FormValue("mobile"))

    csrf          := r.FormValue("csrftoken")
    vil2, _ := json.Marshal(vil)
    if(Debug=="true"){
      fmt.Printf("Marshaled vil %s\n", vil2)
    }
    //fmt.Printf("CSRF %s\n",r.FormValue("csrftoken"))
    if(Debug=="true"){
      log.Printf("csrf vil %s\n",csrf)
    }
    vid := r.FormValue("villager_id")
    session       := r.FormValue("Authorization")

    user, val := core.CheckLogin(session)

//    if({
    if(val && (core.CheckCSRFToken(csrf,false)||(true) ) ) {

        if(Debug=="true"){fmt.Printf("Valid Session %s, vid=%s\n",session,vid)}
        if (vid ==""){
          vid=fmt.Sprintf("%d",user.VillagerID)
          if(Debug=="true"){fmt.Printf("Ussing Session user %s for %v\n",vid,user)}
        }
        vil, err := core.UpdateVillager(vil,vid)
        if err != nil {
          http.Error(w, http.StatusText(400), 400)
          return
        }
        core.CheckCSRFToken(csrf,true)
        if(Debug=="true"){
          fmt.Printf( "Added %s\n",vil.Email)
        }
        jSON,err := json.Marshal(vil)
        fmt.Fprintf(w,"%s",jSON)
        w.WriteHeader(200)

    }else{
      if(Debug=="true"){
        fmt.Printf( "Bad CheckCSRFToken %s or Bad Session %v ",csrf,val)
      }
      w.WriteHeader(400)

    }

}
func HandlePostVillager(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Expose-Headers", "Authorization, Content-Length, Date")

    if(Debug=="true"){
      log.Printf( "In HandlePostVillager, %s!ph=%s\n", r.FormValue("email"),r.FormValue("mobile"))
    }
    vil := new(core.Villager)
    vil.LastName  = RemoveSpaces(r.FormValue("last"))
    vil.FirstName = RemoveSpaces(r.FormValue("first"))
    vil.Email     = RemoveSpaces(r.FormValue("email"))
    vil.Address    = RemoveSpaces(r.FormValue("address"))
    vil.State     = RemoveSpaces(r.FormValue("state"))
    vil.City      = RemoveSpaces(r.FormValue("city"))
    vil.County    = RemoveSpaces(r.FormValue("county"))
    vil.Zip       = RemoveSpaces(r.FormValue("zip"))
    vil.Gender, _ = strconv.ParseInt(r.FormValue("gender"),10,0)
    vil.DOB       = RemoveSpaces(r.FormValue("dob"))
    vil.Mobile    = RemoveSpaces(r.FormValue("mobile"))
    csrf          := r.FormValue("csrftoken")
    vil2, _ := json.Marshal(vil)
    if(Debug=="true"){
      fmt.Printf("Marshaled vil %s\n", vil2)
    }
    //fmt.Printf("CSRF %s\n",r.FormValue("csrftoken"))
    if(Debug=="true"){
      log.Printf("csrf vil %s\n",csrf)
    }


    if(core.CheckCSRFToken(csrf,false)||(true)){
      _, err := core.AddVillager(vil)
      if err != nil {
        if(Debug=="true"){
          fmt.Println( "core.AddVillager Error",err)
        }
        err_str :=fmt.Sprintf("%s",err)
        if strings.Contains(err_str, "email_UNIQUE") {
          if(Debug=="true"){
            fmt.Println( "Email Address Already Used")
          }
          w.WriteHeader(400)
        }else{
          if(Debug=="true"){
            fmt.Println( "Other DB Issue")
          }
          w.WriteHeader(401)
        }
      }else {
        core.CheckCSRFToken(csrf,true)
        if(Debug=="true"){
          fmt.Printf( "Added %s\n",vil.Email)
        }
        w.WriteHeader(200)
      }

    }else{
      if(Debug=="true"){
        fmt.Println( "Bad CheckCSRFToken")
      }
      w.WriteHeader(400)

    }

}

func HandlerDownloadGuideInfoCSV(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")

  session := r.URL.Query().Get("Authorization")
	_, val := core.CheckAuth(session)
	if ! val {
		http.Error(w, "No Admin Access", http.StatusForbidden)
		return
  }
  
  result, err := core.GetProfileInfoListCSV(1)
	CsvResponse(w, result, "guides-list.csv", err)
}

func HandlerDownloadYouthInfoCSV(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")

  session := r.URL.Query().Get("Authorization")
	_, val := core.CheckAuth(session)
	if ! val {
		http.Error(w, "No Admin Access", http.StatusForbidden)
		return
  }
  
  result, err := core.GetProfileInfoListCSV(5)
	CsvResponse(w, result, "youth-list.csv", err)
}

func HandlerGuideList(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  handlerVillagerList(w, r, ps, 1)
}

func HandlerYouthList(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  handlerVillagerList(w, r, ps, 5)
}

func handlerVillagerList(w http.ResponseWriter, r *http.Request, ps httprouter.Params, profileID int64) {
  w.Header().Set("Access-Control-Allow-Origin", "*")

  // session := r.URL.Query().Get("Authorization")
	// _, val := core.CheckAuth(session)
	// if ! val {
	// 	http.Error(w, "No Admin Access", http.StatusForbidden)
	// 	return
  // }
  
  result, err := core.GetVillagersList(profileID)
	JSONResponse(w, result, err)
}

// Function to remove leading and trailing whitespaces from input
func RemoveSpaces(text string) (string){
  if(Debug=="true"){fmt.Printf("Removing Spaces->%s<-\n",text)}
  return strings.TrimSpace(text)
}
