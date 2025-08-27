package api

import (
  "net/http"
	"fmt"
  "github.com/julienschmidt/httprouter"
  "log"
  "encoding/json"
  "github.com/thevillage/villageplaning/core"
  "strings"

)

func HandleCreateFosterYUser (w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")

//  csrf := r.FormValue("csrftoken")
//  if(Debug =="true"){log.Printf("in HandleCreateFosterYUser \ncsrf=>%s<=\n",csrf)}


//  if(core.CheckCSRFToken(csrf,false)){
  if(true){
    user,session,err :=core.CreateFosterYUser(RemoveSpaces(r.FormValue("email")),(r.FormValue("password")))
    if(err != nil){
      w.WriteHeader(400)
      if(Debug =="true"){log.Printf("Error Creating User\nerr=>%v<=\n",err)}
      fmt.Fprintln(w,"InvalidUser")
    }
    w.WriteHeader(200)
    us,err := json.Marshal(user)
    fmt.Fprintf(w,"%s\n%s",us,session)

  }else{
    if(Debug =="true"){
      fmt.Println( "Bad CheckCSRFToken")
    }
    w.WriteHeader(400)
  }

}

func HandleFosterYLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
    w.Header().Set("Access-Control-Allow-Origin", "*")
//    fmt.Fprintf(w, "Login User HERE %s,%s",r.FormValue("password"),r.FormValue("email") )


//  csrf:= r.FormValue("csrftoken")
//  if(Debug =="true"){log.Printf("in FosterYLogin \ncsrf=>%s<=\n",csrf)}

//  if(core.CheckCSRFToken(csrf,false)||true){
  if(true){
    session, val := core.FosterYLogin(r.FormValue("email"),r.FormValue("password"))
    if !val {
      if(Debug =="true"){log.Printf("in HandleFosterYLogin FALSE VAL session %s\n",session)}
      http.Error(w, http.StatusText(400), 400)
      w.Header().Set("Access-Control-Allow-Origin", "*")
      w.WriteHeader(400)
      fmt.Fprintf(w,"%s",session)
      return
    }
    if(Debug =="true"){log.Printf("in HandleFosterYLogin %s\n",session)}

    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.WriteHeader(200)
    fmt.Fprintf(w,"%s",session)

  }else{
    if(Debug =="true"){
      fmt.Println( "Bad CheckCSRFToken")
    }
    w.WriteHeader(400)
  }



}

//  Add a Option to a Question ID
func HandleGetFosterYLoginStatus(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
    w.Header().Set("Access-Control-Allow-Origin", "*")

    if(Debug =="true"){log.Printf("in HandleGetFosterYLoginStatus \nsession=>%s<=\n",r.Header.Get("Authorization"))}
//    fmt.Fprintf(w, "Login User HERE %s,%s",r.FormValue("password"),r.FormValue("email") )
    //log.Printf("in HandleGetStatus %q\n",r.Header.Get("Authorization"))
    user, val := core.CheckFosterYLogin(r.Header.Get("Authorization"))
    opts,_ := json.Marshal(user)

    if !val {
      http.Error(w, http.StatusText(400), 400)
      fmt.Fprintf(w,"%s",opts)
      return
    }
    w.WriteHeader(200)
    fmt.Fprintf(w,"%s",opts)

//    fmt.Fprintf(w,"Valid User %+s\n",user.Email)
}

//  Add a Option to a Question ID
func HandleRefreshFosterYLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    r.ParseForm()
//    fmt.Fprintf(w, "Login User HERE %s,%s",r.FormValue("password"),r.FormValue("email") )
    //log.Printf("in HandleGetStatus %q\n",r.Header.Get("Authorization"))
    w.Header().Set("Access-Control-Allow-Origin", "*")

    user,session, val := core.ReFosterYLogin(r.Header.Get("Authorization"))
    if val == false {
      http.Error(w, http.StatusText(400), 400)
      return
    }
    w.WriteHeader(200)
//    fmt.Fprintf(w,"Valid User %+s\n",user.Email)
    opts,_ := json.Marshal(user)

    fmt.Fprintf(w,"{\"auth\":\"%s\",\"user\":%s}",session,opts)
}


func HandleRegYouths(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  r.ParseForm()
  w.Header().Set("Access-Control-Allow-Origin", "*")
  w.Header().Set("Access-Control-Expose-Headers", "Authorization, Content-Length, Date")

  if(Debug=="true"){
    log.Printf( "In HandleRegYouths, %s!ph=%s\n", r.FormValue("email"),r.FormValue("mobile"))
  }
  youth := new(core.Youth)
  youth.FirstName =  RemoveSpaces(r.FormValue("youth-first"))
  youth.LastName =  RemoveSpaces(r.FormValue("youth-last"))
  youth.Mobile =  RemoveSpaces(r.FormValue("youth-mobile"))
  youth.Zip =  RemoveSpaces(r.FormValue("yotuh-zip"))
  youth.DOB =  RemoveSpaces(r.FormValue("youth-dob"))
  youth.Gender =  RemoveSpaces(r.FormValue("youth-gender"))
  youth.FormerFoster =  RemoveSpaces(r.FormValue("youth-former-foster"))
  youth.HowHeared =  RemoveSpaces(r.FormValue("youth-howheard"))
  youth.Ethinicity =  RemoveSpaces(r.FormValue("youth-ethnicity"))
  youth.CurrentHousingSituation =  RemoveSpaces(r.FormValue("youth-current-housing"))
  youth.LevelOfEducation =  RemoveSpaces(r.FormValue("youth-levelof-education"))
  youth.CurrentEnrolledInScholl =  RemoveSpaces(r.FormValue("youth-enroledin-school"))
  youth.EmploymentStatus =  RemoveSpaces(r.FormValue("youth-employment-status"))
  youth.SubjectsAccel =  RemoveSpaces(r.FormValue("yotuh-accel-subjects"))
  youth.SubjectStruggle =  RemoveSpaces(r.FormValue("youth-struggle-subjects"))
  youth.HobbiesEnjoy =  RemoveSpaces(r.FormValue("youth-hobbies-activities"))
  youth.HobbiesTry =  RemoveSpaces(r.FormValue("youth-hobbies-activities-try"))
  youth.SkillsToLearn =  RemoveSpaces(r.FormValue("youth-life-skills-learn"))
  youth.AccomplishmentOne =  RemoveSpaces(r.FormValue("youth-accomplish-one"))
  youth.AccomplishmentTwo =  RemoveSpaces(r.FormValue("youth-accomplish-two"))
  youth.AccomplishmentThree =  RemoveSpaces(r.FormValue("youth-accomplish-three"))
  youth.FosterCareOne =  RemoveSpaces(r.FormValue("know-fostercare-one"))
  youth.FosterCareTwo =  RemoveSpaces(r.FormValue("know-fostercare-two"))
  youth.FosterCareThree =  RemoveSpaces(r.FormValue("know-fostercare-three"))
  youth.PeopleKnowAboutYouOne =  RemoveSpaces(r.FormValue("know-aboutyou-one"))
  youth.PeopleKnowAboutYouTwo =  RemoveSpaces(r.FormValue("know-aboutyou-two"))
  youth.PeopleKnowAboutYouThree =  RemoveSpaces(r.FormValue("know-aboutyou-three"))
  youth.VillageSponsorName =  RemoveSpaces(r.FormValue("village-sponsor-name"))
  youth.VillageSponsorEmail =  RemoveSpaces(r.FormValue("village-sponsor-relationship"))
  youth.VillageSponsorMobile =  RemoveSpaces(r.FormValue("village-sponsor-email"))
  youth.VillageSponsorRelationship =  RemoveSpaces(r.FormValue("village-sponsor-mobilephone"))
  youth.GeneralComments =  RemoveSpaces(r.FormValue("general-comments"))
  csrf          := r.FormValue("csrftoken")
  youth2, _ := json.Marshal(youth)
  if(Debug=="true"){
    fmt.Printf("Marshaled youth %s\n", youth2)
  }
  //fmt.Printf("CSRF %s\n",r.FormValue("csrftoken"))
  if(Debug=="true"){
    log.Printf("csrf youth %s\n",csrf)
  }


  if(core.CheckCSRFToken(csrf,false)||(true)){
 

    _, err := core.RegYouths(youth)
    if err != nil {
      if(Debug=="true"){
        log.Fatal(err);
        fmt.Println( "core.RegVillager Error",err)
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
        fmt.Printf( "Added %s and %s\n",youth.FirstName,youth.LastName)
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