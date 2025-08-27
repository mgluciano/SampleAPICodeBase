package core

import (
    "fmt"
    "log"
    "errors"
    "strconv"
    "time"
    "math"
    "sort"
    "strings"
    _ "github.com/go-sql-driver/mysql"
)

type ProfileOption struct {
    Id int64
    OptionText string
    TextBox int64
    QuestionId int64
}

type ProfileOptions struct {
    ProfileId   int64
    Options []*ProfileOption
}

func (r ProfileOptions) GetOption(optionId int64) (*ProfileOption) {
    for _, opt := range r.Options {
        if opt.Id == optionId {
            return opt
        }
    }
    return nil
}

func (r ProfileOptions) GetOptionText(optionId int64) (string) {
    opt := r.GetOption(optionId)
    if opt != nil {
        return opt.OptionText
    }
    return ""
}

var pairingFunctions = map[string]func(Villager, []SelectedOption, Villager, []SelectedOption, MappingSet, bool) (FilterSetResult, error) {
    "ApplyAgeFilter": ApplyAgeFilter,
}

func GetPairs(youthID int64) (interface{}, error) {
    if youthID <= 0 {
        log.Println("Error: invalid youthID", youthID)
        return nil, errors.New("Invalid youthID")
    }

    youth, err := GetOneVillager(strconv.Itoa(int(youthID)))
    if err != nil {
        log.Println("Error: Youth not found", youthID)
        return nil, err
    }

    youthOptions, err := GetSelectedOptions(youthID)
    if err != nil {
        return nil, err
    }
    fmt.Println(youthOptions)

    guideIDs, err := GetGuideList()
    if err != nil {
        return nil, err
    }

    result := make([]MatchResult, 0)
    for i, guideID := range guideIDs {
        fmt.Println(i, guideID)
        matchResult, err := MatchGuideAndYouth(youth, youthOptions, guideID)
        if err != nil {
            log.Println("Error: could not match with youth and guide ", youth.Id, guideID, err)
            continue
        }
        SavePair(youthID, &matchResult)
        result = append(result, matchResult)
    }

    sort.SliceStable(result, func(i, j int) bool {
        if result[i].MatchPercent == result[j].MatchPercent {
            return result[i].MatchedOptionsCount > result[j].MatchedOptionsCount
        }
        return result[i].MatchPercent > result[j].MatchPercent
    })

    return result, err
}


func GetSelectedOptions(villager_id int64) ([]SelectedOption, error) {
    Connect(DbR)
    
    sql := `SELECT qo.question_id, vqo.option_id, IFNULL(qo.option_text, ""), IFNULL(vqo.free_form_answer, "") 
    FROM villager_question_options vqo 
    LEFT JOIN question_options qo ON qo.id=vqo.option_id
    WHERE vqo.villager_id=? AND question_id IS NOT NULL`
    rows, err := DbR.Query(sql, villager_id)
    opts := make([]SelectedOption, 0)
    if err == nil {
        defer rows.Close()

        for rows.Next() {
            opt := SelectedOption{}
            err := rows.Scan(&opt.QuestionId, &opt.OptionId, &opt.OptionText, &opt.FreeText)
            if err != nil {
                log.Println("Error: GetSelectedOptions: Scan: ", err, "sql:", sql, villager_id)
                return opts, err
            }
            opts = append(opts, opt)
        }
        err = rows.Err();
    }

    if err != nil {
        return nil, err
    }
    return opts, nil
}

func GetGuideList() ([]int64, error) {
    Connect(DbR)
    
    rows, err := DbR.Query(`SELECT v.id 
        FROM villager v 
        LEFT JOIN email_preferences e ON (e.email=v.email)
        WHERE v.profile_id=1
        AND e.verified=2`)
    res := make([]int64, 0)
    if err == nil {
        defer rows.Close()

        for rows.Next() {
            var villagerID int64
            err := rows.Scan(&villagerID)
            if err != nil {
                return res, err
            }
            res = append(res, villagerID)
        }
        err = rows.Err();
    }

    if err != nil {
        return nil, err
    }
    return res, nil
}

func getOptionIdListWithText(options []SelectedOption, questionId int64) ([]int64, string) {
    optionIds := make([]int64, 0)
    freeText := ""
    for _, opt := range options {
        if opt.QuestionId != questionId {
            continue
        }
        optionIds = append(optionIds, opt.OptionId)
        if len(opt.FreeText) > 0 {
            if len(freeText) > 0 {
                freeText = freeText + "; " + opt.FreeText
            } else {
                freeText = opt.FreeText
            }
        }
    }
    return optionIds, freeText
}

func MatchGuideAndYouth(youth Villager, youthOptions []SelectedOption, guideID int64) (MatchResult, error) {

    matchResult := MatchResult{
        GuideId: guideID,
        GuideName: "",
        MatchPercent: 0,
        AvailableOptionsCount: 0,
        MatchedOptionsCount: 0,
        MatchingSets: map[string]MatchingSetResult{},
        MustHaveFilters: FilterResult{
            Pass: true,
            FilterSets: make([]FilterSetResult, 0),
        },
        MustNotHaveFilters: FilterResult{
            Pass: true,
            FilterSets: make([]FilterSetResult, 0),
        },
    }

    guide, err := GetOneVillager(strconv.Itoa(int(guideID)))
    if err != nil {
        log.Println("Error: Could not find Guide", guideID)
        return matchResult, err
    }
    matchResult.GuideName = guide.FirstName + " " + guide.LastName
    guideOptions, err := GetSelectedOptions(guideID)
    if err != nil {
        log.Println("Error: Could not find Guide options", guideID, err)
        return matchResult, err
    }
    
    for matchSetKey, matchSet := range YGPairingMatchingSets {

        youthOptionIds, youthFreeText := getOptionIdListWithText(youthOptions, matchSet.YouthQuestionId)
        guideOptionIds, guideFreeText := getOptionIdListWithText(guideOptions, matchSet.GuideQuestionId)

        matchedYIDs, matchedGIDs := MatchOptions(matchSet.Mapping, youthOptionIds, guideOptionIds)
        mSetResult := MatchingSetResult{
            TotalCount: int64(len(youthOptionIds)),
            MatchingCount: int64(len(matchedYIDs)),
            YouthOptionIds: youthOptionIds,
            YouthFreeForm: youthFreeText,
            GuideOptionIds: guideOptionIds,
            GuideFreeForm: guideFreeText,
            YouthMatchingOptionIds: matchedYIDs,
            GuideMatchingOptionIds: matchedGIDs,
        }

        matchResult.AvailableOptionsCount += int64(len(youthOptionIds))
        matchResult.MatchedOptionsCount += int64(len(matchedYIDs))

        if len(matchedYIDs) > 0 {
            fmt.Println("Matches", matchSetKey, matchedYIDs, matchedGIDs, guideID)    
        }
        matchResult.MatchingSets[matchSetKey] = mSetResult
    }
    matchResult.MatchPercent = float64(matchResult.MatchedOptionsCount)/float64(matchResult.AvailableOptionsCount) * 100;
    
    log.Println("Next filter Youth and Guide", youth, guide)

    // apply 'must have' filters
    mustHaveFilterResult, err := ApplyFilterMaps(youth, youthOptions, guide, guideOptions, YGPairingInclusionFilterMaps, true)
    if err == nil {
        matchResult.MustHaveFilters = mustHaveFilterResult
    }

    mustNotHaveFilterResult, err := ApplyFilterMaps(youth, youthOptions, guide, guideOptions, YGPairingExclusionFilterMaps, false)
    if err == nil {
        matchResult.MustNotHaveFilters = mustNotHaveFilterResult
    }

    return matchResult, err
}

func GetCareerMapping() (OptionMap) {
    return OptionMap{
        1345: {1207},  // Handling the money and accounting at a company
        1346: {1209,1208},  // Arts & Design
        1347: {1210},  // Banking or Investments
        1348: {1211},  // Taking care of customers and managing a customer service team.
        1349: {1212},  // Teaching or working at a university
        1350: {1213,1217},  // Developing software or IT support
        1351: {1214},  // Owning my own business
        1352: {1215},  // Working for the city or the government
        1353: {1216},  // Helping companies with their employees (hiring and keeping them happy)
        1354: {1218},  // An attorney, paralegal, or judge
        1355: {1221},  // Being a doctor, physician or dental assistant, nurse, vet, etc.
        1357: {1222},  // Media & Communications
        1358: {1223},  // Military & Protective Services
        1359: {1224},  // Non-Profit & Social Service
        1360: {1225},  // Operations & Manufacturing
        1361: {1227},  // Selling homes
        1362: {1226,1220},  // Leading and managing a team
        1363: {1228},  // Being a scientist
        1364: {1229,1219},  // Sales
        1365: {1230},  // Writing and Editing for online articles, social media posts
        1392: {1231},  // Other
    }
}

// frmOptions -> youth options
// toOtions -> guide options
func MatchOptions(optMapping OptionMap, frmOptions []int64, toOptions []int64) ([]int64, []int64) {
    matchedFrmIDs := make([]int64, 0)
    matchedToIDs := make([]int64, 0)
    for _, frmOptID := range frmOptions {
        // for each option that youth selected,
        // get mapped guide options
        mappedIDs, ok := optMapping[frmOptID]
        if !ok {
            continue
        }
        for _, mappedID := range mappedIDs {
            // for each mapped guide option,
            // see if it is selected by guide
            if InArray(toOptions, mappedID) {
                fmt.Println("Matched", frmOptID, mappedID)
                matchedFrmIDs = append(matchedFrmIDs, frmOptID)
                matchedToIDs = append(matchedToIDs, mappedID)
            }
        }
    }
    return matchedFrmIDs, matchedToIDs
}

func GetProfileOptionsForId(profileID int64) (*ProfileOptions, error) {
    Connect(DbR)

    rows, err := DbR.Query(`SELECT qo.id, qo.option_text, qo.text_box, qo.question_id FROM question_options qo
    LEFT JOIN question_profile qp ON qp.question_id=qo.question_id
    WHERE qp.profile_id=?`, profileID)
    options := make([]*ProfileOption, 0)
    if err == nil {
        defer rows.Close()

        for rows.Next() {
            opt := new(ProfileOption)
            err := rows.Scan(&opt.Id, &opt.OptionText, &opt.TextBox, &opt.QuestionId)
            if err != nil {
                return nil, err
            }
            options = append(options, opt)
        }
        err = rows.Err();
    }

    if err != nil {
        return nil, err
    }

    return &ProfileOptions{
        ProfileId: profileID,
        Options: options,
    }, nil
}

// filtering

func ApplyFilterMaps(youth Villager, youthOptions []SelectedOption, guide Villager, guideOptions []SelectedOption, filterMaps map[string]MappingSet, inclusive bool) (FilterResult, error) {
    result := FilterResult{
        Pass: true,
        FilterSets: make([]FilterSetResult, 0),
    }
    for filterKey, filter := range filterMaps {
        var filterSetResult FilterSetResult
        var err error
        if len(filter.MapFunction) > 0 {
            filterSetResult, err = pairingFunctions[filter.MapFunction](youth, youthOptions, guide, guideOptions, filter, inclusive)
        } else {
            filterSetResult, err = ApplyPairingFilter(youth, youthOptions, guide, guideOptions, filterKey, filter, inclusive)
        }
        if err != nil {
            log.Println("Error: could not apply must have filter ", youth.Id, guide.Id, filterKey, err)
            continue
        }
        result.FilterSets = append(result.FilterSets, filterSetResult)
        if !filterSetResult.Pass {
            result.Pass = false
        }
    }
    return result, nil
}

func getSelectedOptionsForQuestion(options []SelectedOption, questionID int64) ([]string, []int64) {
    selectedOptions := make([]string, 0)
    selectedOptionIds := make([]int64, 0)
    for _, opt := range options {
        if opt.QuestionId != questionID {
            continue
        }
        selectedOptions = append(selectedOptions, opt.OptionText)
        selectedOptionIds = append(selectedOptionIds, opt.OptionId)
    }
    return selectedOptions, selectedOptionIds
}

func ApplyPairingFilter(youth Villager, youthOptions []SelectedOption, guide Villager, guideOptions []SelectedOption, attribute string, filterMap MappingSet, inclusive bool) (FilterSetResult, error) {

    // loop over options and filter by question id
    youthOptionsList, youthOptionIds := getSelectedOptionsForQuestion(youthOptions, filterMap.YouthQuestionId)
    guideOptionsList, guideOptionIds := getSelectedOptionsForQuestion(guideOptions, filterMap.GuideQuestionId)

    filterSet := FilterSetResult{
        Parameter: attribute,
        YouthOptionIds: youthOptionIds,
        GuideOptionIds: guideOptionIds,
        MatchingYouthOptionId: 0,
        MatchingGuideOptionId: 0,
        Pass: false,
    }
    
    if len(youthOptionsList) == 0 {
        filterSet.Pass = true  // youth did not mention any preference, so anyone can be paired
    } else {
        if inclusive {
            // until there is a match found, assume we cannot pair
            filterSet.Pass = false
        } else {
            // unless there is a mismatch found, assume we can pair
            filterSet.Pass = true
        }
        for i, youthOpt := range youthOptionsList {
            log.Println("ApplyPairingFilter", guide.Id, attribute, guideOptionsList, youthOpt)
            idx := ArrayIndexOf(guideOptionsList, youthOpt)
            if idx >= 0 {
                if inclusive {
                    // there is a match, we can pair
                    filterSet.Pass = true
                } else {
                    // there is a matching exclusion criteria, we cannot pair
                    filterSet.Pass = false
                }
                filterSet.MatchingYouthOptionId = youthOptionIds[i]
                filterSet.MatchingGuideOptionId = guideOptionIds[idx]
                break
            }
        }
    }
    log.Println("ApplyPairingFilter", guide.Id, attribute, inclusive, filterSet)

    return filterSet, nil
}

func GetAge(dob string) (int64, error) {
    dobTime, err := time.Parse("2006-01-02", dob)
    if err != nil{
        log.Println("Could not convert dob. ", dob, err)
        return 0, err
    }

    currentTime := time.Now()
    return int64(math.Floor(currentTime.Sub(dobTime).Hours() / 24 / 365)), nil
}

func ApplyAgeFilter(youth Villager, youthOptions []SelectedOption, guide Villager, guideOptions []SelectedOption, filterMap MappingSet, inclusive bool) (FilterSetResult, error) {
    attribute := "Age"
    _, youthOptionIds := getSelectedOptionsForQuestion(youthOptions, filterMap.YouthQuestionId)

    filterSet := FilterSetResult{
        Parameter: attribute,
        YouthOptionIds: youthOptionIds,
        MatchingYouthOptionId: 0,
        MatchingGuideOptionId: 0,
        Pass: false,
    }

    guideAge, err := GetAge(guide.DOB)
    if err != nil{
        log.Println("Could not convert guide dob. ", guide.DOB, err)
        return filterSet, errors.New("")
    }
    filterSet.GuideAttribute = strconv.Itoa(int(guideAge)) + " Years"

    if len(youthOptionIds) == 0 {
        filterSet.Pass = true
    } else {
        if inclusive {
            // until there is a match found, assume we cannot pair
            filterSet.Pass = false
        } else {
            // unless there is a mismatch found, assume we can pair
            filterSet.Pass = true
        }
        optionToAgeMap := filterMap.Mapping
        for optionID, ageRange := range optionToAgeMap {
            if guideAge >= ageRange[0] && guideAge <= ageRange[1] {
                log.Println("Guide Age: ", guideAge, " falls under age range: ", ageRange, youthOptionIds, "optionID", optionID)
                if InArray(youthOptionIds, optionID) {
                    if inclusive {
                        log.Println("Guide Age: Pass ", guideAge, " falls under age range: ", ageRange, inclusive)
                        // there is a match, we can pair
                        filterSet.Pass = true
                    } else {
                        log.Println("Guide Age: Fail ", guideAge, " falls under age range: ", ageRange, inclusive)
                        // there is a matching exclusion criteria, we cannot pair
                        filterSet.Pass = false
                    }
                    filterSet.MatchingYouthOptionId = optionID
                }
                break
            }
        }
    }
    
    return filterSet, nil
}

func GetPairId(youthId int64, guideId int64) (int64, bool, error) {
    sql := `SELECT id, selected FROM youth_guide_pairs WHERE youth_id=? AND guide_id=? LIMIT 1`
    rows, err := Db.Query(sql, youthId, guideId)
    if err != nil {
        log.Println("Error GetPairId in SELECT %v", err)
        return 0, false, err
    }
    defer rows.Close()

    var pairID int64 = 0
    var selected int = 0
    for rows.Next() {
        err := rows.Scan(&pairID, &selected)
        if err != nil {
            log.Println("Error GetPairId in Scan %v", err)
            return 0, false, err
        }
        break
    }
    var isSelected bool = (selected == 1)
    
    return pairID, isSelected, err
}

func SavePair(youthId int64, match *MatchResult) (error) {

    Connect(Db)
    
    // add to youth_guide_pairs
    pairID, isSelected, err := GetPairId(youthId, match.GuideId)
    if err != nil {
        return err
    }

    match.Selected = isSelected

    if pairID == 0 {
        sql := `INSERT INTO youth_guide_pairs 
            (youth_id, guide_id, match_percent, available_options_count, matched_options_count, must_haves_pass, must_not_haves_pass, selected, manual, created, updated, selected_date)        
            VALUES
            (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW(), NULL)`
        res, err := Db.Exec(sql, 
            youthId, 
            match.GuideId, 
            match.MatchPercent, 
            match.AvailableOptionsCount,
            match.MatchedOptionsCount,
            b2i(match.MustHaveFilters.Pass),
            b2i(match.MustNotHaveFilters.Pass),
            0,
            0,
        )
        if err != nil {
            log.Println("Error SavePair in INSERT %v %v", err, sql)
            return err
        }
        pairID, _ = res.LastInsertId()
    } else {
        sql := `UPDATE youth_guide_pairs 
            SET match_percent = ?, 
                available_options_count = ?, 
                matched_options_count = ?, 
                must_haves_pass = ?, 
                must_not_haves_pass = ?, 
                updated = NOW()        
            WHERE id = ?`
        _, err := Db.Exec(sql, 
            match.MatchPercent, 
            match.AvailableOptionsCount,
            match.MatchedOptionsCount,
            b2i(match.MustHaveFilters.Pass),
            b2i(match.MustNotHaveFilters.Pass),
            pairID, 
        )
        if err != nil {
            log.Println("Error SavePair in INSERT %v %v", err, sql)
            return err
        }
    }

    // save matching sets
    // delete existing sets
    _, err = Db.Exec(`DELETE FROM youth_guide_match_data WHERE pair_id=?`, pairID)
    for attribute, matchingSet := range match.MatchingSets {
        SaveMatchingSet(pairID, attribute, matchingSet)
    }

    // save filter results
    _, err = Db.Exec(`DELETE FROM youth_guide_filter_data WHERE pair_id=?`, pairID)
    // save must haves
    for _, filterResult := range match.MustHaveFilters.FilterSets {
        SaveFilterResult(pairID, "MustHave", filterResult)
    }

    // save must NOT haves
    for _, filterResult := range match.MustNotHaveFilters.FilterSets {
        SaveFilterResult(pairID, "MustNotHave", filterResult)
    }

    return nil
}

func SaveFilterResult(pairID int64, filterType string, filterResult FilterSetResult) (error) {
    // Parameter       string
    // YouthOptionIds   []int64
    // GuideOptionIds   []int64
    // MatchingYouthOptionId int64
    // MatchingGuideOptionId int64
    // GuideAttribute   string
    // YouthAttribute   string
    // Pass            bool
    sql := `INSERT INTO youth_guide_filter_data 
        (pair_id, filter_type, parameter, youth_option_ids, guide_option_ids, matching_youth_option_id, matching_guide_option_id, guide_attribute, youth_attribute, pass) 
        VALUES
        (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
    _, err := Db.Exec(sql, 
        pairID,
        filterType, 
        filterResult.Parameter,
        JoinSliceInt(filterResult.YouthOptionIds, ","),
        JoinSliceInt(filterResult.GuideOptionIds, ","),
        filterResult.MatchingYouthOptionId,
        filterResult.MatchingGuideOptionId,
        filterResult.GuideAttribute,
        filterResult.YouthAttribute,
        b2i(filterResult.Pass),
    )
    if err != nil {
        log.Println("Error in SaveFilterResult INSERT %v %v %v", err, filterType, filterResult)
    }

    return err
}

func SaveMatchingSet(pairID int64, attribute string, matchingSet MatchingSetResult) (error) {
    // TotalCount         int64
    // MatchingCount      int64
    // YouthOptionIds      []int64
    // YouthFreeForm       string
    // GuideOptionIds      []int64
    // GuideFreeForm       string
    // YouthMatchingOptionIds    []int64
    // GuideMatchingOptionIds    []int64

    sql := `INSERT INTO youth_guide_match_data 
        (pair_id, attribute, total_count, matching_count, youth_option_ids, youth_free_form, guide_option_ids, guide_free_form, youth_matching_option_ids, guide_matching_option_ids) 
        VALUES
        (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
    _, err := Db.Exec(sql, 
        pairID,
        attribute, 
        matchingSet.TotalCount,
        matchingSet.MatchingCount,
        JoinSliceInt(matchingSet.YouthOptionIds, ","),
        matchingSet.YouthFreeForm,
        JoinSliceInt(matchingSet.GuideOptionIds, ","),
        matchingSet.GuideFreeForm,
        JoinSliceInt(matchingSet.YouthMatchingOptionIds, ","),
        JoinSliceInt(matchingSet.GuideMatchingOptionIds, ","),
    )
    if err != nil {
        log.Println("Error in SaveMatchingSet INSERT %v %v %v", err, attribute, matchingSet)
    }

    return err
}

func SelectPair(youthID int64, guideID int64, manual bool) (error) {
    Connect(Db)

    pairID, _, err := GetPairId(youthID, guideID)
    if err != nil {
        return err
    }

    if pairID != 0 {
        // update
        sql := `UPDATE youth_guide_pairs 
            SET selected = ?, 
                manual = ?, 
                selected_date = NOW()
            WHERE id = ?`
        _, err := Db.Exec(sql, 
            1, 
            b2i(manual),
            pairID, 
        )
        if err != nil {
            log.Println("Error SelectPair in UPDATE %v %v", err, sql)
            return err
        }
    } else {
        // insert
        sql := `INSERT INTO youth_guide_pairs 
            (youth_id, guide_id, match_percent, available_options_count, matched_options_count, must_haves_pass, must_not_haves_pass, selected, manual, created, updated, selected_date)        
            VALUES
            (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW(), NOW()`
        res, err := Db.Exec(sql, 
            youthID, 
            guideID, 
            0, 
            0,
            0,
            0,
            0,
            1,
            b2i(manual),
        )
        if err != nil {
            log.Println("Error SelectPair in INSERT %v %v", err, sql)
            return err
        }
        pairID, _ = res.LastInsertId()
        log.Println("SelectPair: craeted new entry for pair: %v", pairID)
    }
    log.Println("Pairing selected youth:%v guide:%v manual:%v", youthID, guideID, manual)
    return nil
}

func DeselectPair(youthID int64, guideID int64) (error) {
    Connect(Db)

    pairID, _, err := GetPairId(youthID, guideID)
    if err != nil {
        return err
    }

    if pairID != 0 {
        // update
        sql := `UPDATE youth_guide_pairs 
            SET selected = 0, 
                manual = 0, 
                updated = NOW()
            WHERE id = ?`
        _, err := Db.Exec(sql, pairID)
        if err != nil {
            log.Println("Error DeselectPair in UPDATE %v %v", err, sql)
            return err
        }
    }
    log.Println("Pairing removed youth:%v guide:%v", youthID, guideID)
    return nil
}

// GetGuideYouthList returns the list of guides along with their assigned youths
func GetGuideYouthList() ([][]string, error){
    Connect(DbR)

    result := make([][]string, 0)

    sql := `SELECT vg.id as guide_id, CONCAT(IFNULL(vg.first_name, ''), ' ', IFNULL(vg.last_name, '')) as guide_name, IFNULL(vg.email,'') as guide_email, IFNULL(vg.mobile,'') as guide_mobile,
            CONCAT(IFNULL(vy.first_name,''), ' ', IFNULL(vy.last_name,'')) as youth_name, IFNULL(vy.mobile,'') as youth_mobile
        FROM youth_guide_pairs ygp 
        JOIN villager vg ON vg.id = ygp.guide_id
        JOIN villager vy ON vy.id = ygp.youth_id
        WHERE ygp.selected = 1
        ORDER BY guide_name, guide_id`
    rows, err := DbR.Query(sql)
    if err != nil {
        log.Println("Error GetGuideYouthList in SELECT", err)
        return result, err
    }
    defer rows.Close()

    type ListItem struct {
        GuideID   int64
        GuideName  string
        GuideEmail  string
        GuidePhone  string
        GuideMobile string
        YouthName string
        YouthMobile string
    }
    var lastGuideID int64 = 0
    result = append(result, []string{"Guide Name", "Guide Email", "Guide Phone", "Youth Name", "Youth Mobile"})
    for rows.Next() {
        g := ListItem{}
        err := rows.Scan(&g.GuideID, &g.GuideName, &g.GuideEmail, &g.GuidePhone, &g.YouthName, &g.YouthMobile)
        if err != nil {
            log.Println("Error GetGuideYouthList in Scan", err)
            return result, err
        }
        if lastGuideID == g.GuideID {
            result = append(result, []string{"", "", "", g.YouthName, g.YouthMobile})
        } else {
            lastGuideID = g.GuideID
            result = append(result, []string{g.GuideName, g.GuideEmail, g.GuidePhone, g.YouthName, g.YouthMobile})
        }
    }

    return result, err
}


func b2i(b bool) int8 {
    if b {
        return 1
    }
    return 0
}

func JoinSliceInt(a []int64, delim string) string {
    b := make([]string, len(a))
    for i, v := range a {
        b[i] = strconv.Itoa(int(v))
    }

    return strings.Join(b, delim)
}
