package api
import (
    "fmt"
    "github.com/julienschmidt/httprouter"
    "strconv"
    "log"
    "encoding/json"
    "net/http"
    "github.com/thevillage/villageplaning/core"

)

func HandleAdminEmailPref(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug =="true"){log.Print("in HandleAdminEmailPref")}

  r.ParseForm()
  session   := r.FormValue("Authorization")


  if(Debug =="true"){log.Printf("in HandleAdminEmailPref session=%s\n",session)}

  _, val := core.CheckAuth(session)
  if(val){

    eps, err := core.GetAdminEmailPref()
    if err != nil {
      http.Error(w, http.StatusText(500), 500)
      return
    }

    ep,err := json.Marshal(eps)
    fmt.Fprintf(w,"%s",ep)
  }else{
    w.WriteHeader(400)
    fmt.Fprintln(w,"INVALID SESSION",)
  }

}

// HandlePairingList return the list of Youth Guide pairs
func HandlePairingList(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug =="true"){log.Print("in HandlePairingList")}

  r.ParseForm()

  query := r.URL.Query()
  youthID, _ := strconv.ParseInt(query.Get("youthid"), 10, 64)
  data, err := core.GetPairs(youthID)

  JSONResponse(w, data, err)
}


// HandlePairingList return the list of Youth Guide pairs
func HandleGuideList(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")
  if(Debug =="true"){log.Print("in HandlePairingList")}

  r.ParseForm()

  query := r.URL.Query()
  youthID, _ := strconv.ParseInt(query.Get("youthid"), 10, 64)
  data, err := core.GetPairs(youthID)

  JSONResponse(w, data, err)
}

func HasAdminAccess(w http.ResponseWriter, r *http.Request) (bool) {
  session := r.URL.Query().Get("Authorization")
	_, val := core.CheckAuth(session)
	if ! val {
		http.Error(w, "No Admin Access", http.StatusForbidden)
		return false
  }
  return true
}


func HandlePairingYouthList(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")

  if !HasAdminAccess(w, r) { return }
  
  result, err := core.GetVillagersList(5)
  if err == nil {
    result, err = core.AddYouthGoalsList(result)
    result, _ = core.AddPairingDetailsToYouthList(result)
  }
	JSONResponse(w, result, err)
}

func HandlePairingGuideList(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")

  if !HasAdminAccess(w, r) { return }
  
  result, err := core.GetVillagersList(1)
  if err == nil {
    verified := make([]*core.VillagerListItem, 0)
    for _, v := range result {
      if v.Verified == "Yes" {
        verified = append(verified, v)
      }
    }
    result = verified
    result, err = core.AddYouthGoalsList(result)
    result, _ = core.AddPairingDetailsToYouthList(result)
  }
	JSONResponse(w, result, err)
}

func HandleOptionsList(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")

  if !HasAdminAccess(w, r) { return }

  result := make(map[string]interface{}, 0)
  guideOptions, err := core.GetProfileOptionsList(1)
  if err != nil {
    log.Println("Error while retriving options list of guide profile: %v", err)
  }
  result["guide"] = guideOptions
  youthOptions, err := core.GetProfileOptionsList(5)
  if err != nil {
    log.Println("Error while retriving options list of youth profile: %v", err)
  }
  result["youth"] = youthOptions
  JSONResponse(w, result, err)
}

func HandleSelectPair(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")

  if !HasAdminAccess(w, r) { return }

  r.ParseForm()
  youthID, err := strconv.ParseInt(r.FormValue("youthid"), 10, 64)
  if err != nil {
    JSONResponse(w, nil, err)
    return
  }

  guideID, err := strconv.ParseInt(r.FormValue("guideid"), 10, 64)
  if err != nil {
    JSONResponse(w, nil, err)
    return
  }

  manual, err := strconv.ParseBool(r.FormValue("manual"))
  if err != nil {
    JSONResponse(w, nil, err)
    return
  }

  err = core.SelectPair(youthID, guideID, manual)
  JSONResponse(w, nil, err)
}

func HandleRemovePair(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")

  if !HasAdminAccess(w, r) { return }

  r.ParseForm()
  youthID, err := strconv.ParseInt(r.FormValue("youthid"), 10, 64)
  if err != nil {
    JSONResponse(w, nil, err)
  }

  guideID, err := strconv.ParseInt(r.FormValue("guideid"), 10, 64)
  if err != nil {
    JSONResponse(w, nil, err)
  }

  err = core.DeselectPair(youthID, guideID)
  JSONResponse(w, nil, err)
}

func HandleGuideYouthListCSV(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
  w.Header().Set("Access-Control-Allow-Origin", "*")

  if !HasAdminAccess(w, r) { return }

  result, err := core.GetGuideYouthList()
  CsvResponse(w, result, "guide-youth-list.csv", err)
}
