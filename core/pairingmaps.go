package core

import (
    // "fmt"
    // "log"
    // "errors"
    // _ "github.com/go-sql-driver/mysql"
)

type OptionMap map[int64][]int64

type MappingSet struct {
    YouthQuestionId int64
    GuideQuestionId int64
    Mapping         OptionMap
    MapFunction     string
}

type SelectedOption struct {
    QuestionId  int64
    OptionId    int64
    OptionText  string
    FreeText    string
}

type FilterSetResult struct {
    Parameter       string
    YouthOptionIds   []int64
    GuideOptionIds   []int64
    MatchingYouthOptionId int64
    MatchingGuideOptionId int64
    GuideAttribute   string
    YouthAttribute   string
    Pass            bool
}

type MatchingSetResult struct {
    TotalCount         int64
    MatchingCount      int64
    YouthOptionIds      []int64
    YouthFreeForm       string
    GuideOptionIds      []int64
    GuideFreeForm       string
    YouthMatchingOptionIds    []int64
    GuideMatchingOptionIds    []int64
}

type FilterResult struct {
    Pass        bool
    FilterSets  []FilterSetResult
}

type MatchResult struct {
    GuideId     int64
    GuideName    string
    MatchPercent float64
    AvailableOptionsCount int64
    MatchedOptionsCount int64
    MatchingSets map[string]MatchingSetResult
    MustHaveFilters FilterResult
    MustNotHaveFilters FilterResult
    Selected   bool
}

var YGPairingMatchingSets = map[string]MappingSet{
    "Careers": MappingSet{
        YouthQuestionId: 70,
        GuideQuestionId: 50,
        Mapping: OptionMap{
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
        },
    },
    "HobbiesEnjoyed": MappingSet{
        YouthQuestionId: 68,
        GuideQuestionId: 53,
        Mapping: OptionMap{
            1323: {1249},  // Arts and Crafts (e.g. drawing, photography, making things)
            1324: {1250},  // Cooking and Baking
            1325: {1251},  // Music
            1326: {1252},  // Reading and Writing
            1327: {1253},  // Outdoors (e.g. hiking, fishing, camping)
            1328: {1254},  // Physical Activity and Sports (e.g. dance, basketball, tennis, running)
            1329: {1255},  // Games (e.g. cards, video games)
            1330: {1256},  // Pets and Animals
            1331: {1257},  // Personal Growth (e.g. self-help, meditation)
            1332: {1258},  // Building/Fixing Things (e.g. household items, cars, woodworking)
        },
    },
    "HobbiesToTry": MappingSet{
        YouthQuestionId: 69,
        GuideQuestionId: 53,
        Mapping: OptionMap{
            1334: {1249},  // Arts and Crafts (e.g. drawing, photography, making things)
            1335: {1250},  // Cooking and Baking
            1336: {1251},  // Music
            1337: {1252},  // Reading and Writing
            1338: {1253},  // Outdoors (e.g. hiking, fishing, camping)
            1339: {1254},  // Physical Activity and Sports (e.g. dance, basketball, tennis, running)
            1340: {1255},  // Games (e.g. cards, video games)
            1341: {1256},  // Pets and Animals
            1342: {1257},  // Personal Growth (e.g. self-help, meditation)
            1343: {1258},  // Building/Fixing Things (e.g. household items, cars, woodworking)
        },
    },
    "Skills": MappingSet{
        YouthQuestionId: 71,
        GuideQuestionId: 54,
        Mapping: OptionMap{
            1367: {1260},  // Goal Setting & Planning
            1368: {1261},  // Time Management
            1369: {1262},  // Organization
            1370: {1263},  // Budgeting
            1371: {1264},  // Basic Nutrition and Fitness
            1372: {1265},  // Effective Communication
            1373: {1266},  // Household Management
            1374: {1267},  // Workplace Etiquette
        },
    },
};

var YGPairingInclusionFilterMaps = map[string]MappingSet{
    "Age": MappingSet{
        YouthQuestionId: 84,
        GuideQuestionId: 9,
        Mapping: OptionMap{
            1434:	{25, 35},
            1435:	{36, 50},
            1436:	{51, 65},
            1437:	{65, 80},
            1438:	{80, 999},
        },
        MapFunction: "ApplyAgeFilter",
    },
    "Ethnicity": MappingSet{
        YouthQuestionId: 82,
        GuideQuestionId: 21,
    },
    "Gender": MappingSet{
        YouthQuestionId: 83,
        GuideQuestionId: 24,
    },
    "Religion": MappingSet{
        YouthQuestionId: 85,
        GuideQuestionId: 22,
    },
};

var YGPairingExclusionFilterMaps = map[string]MappingSet{
    "Age": MappingSet{
        YouthQuestionId: 80,
        GuideQuestionId: 9,
        Mapping: OptionMap{
            1411:	{25, 35},
            1412:	{36, 50},
            1413:	{51, 65},
            1414:	{65, 80},
            1415:	{80, 999},
        },
        MapFunction: "ApplyAgeFilter",
    },
    "Ethnicity": MappingSet{
        YouthQuestionId: 78,
        GuideQuestionId: 21,
    },
    "Gender": MappingSet{
        YouthQuestionId: 79,
        GuideQuestionId: 24,
    },
    "Religion": MappingSet{
        YouthQuestionId: 81,
        GuideQuestionId: 22,
    },
}

// var YGPairingExclusionFilterMaps = map[string]MappingSet{
//     "Age": MappingSet{
//         YouthQuestionId: 84,
//         GuideQuestionId: 9,
//         Mapping: OptionMap{
//             1434:	{25, 35},
//             1435:	{36, 50},
//             1436:	{51, 65},
//             1437:	{65, 80},
//             1438:	{80, 999},
//         },
//     },
//     "Ethnicity": MappingSet{
//         YouthQuestionId: 82,
//         GuideQuestionId: 21,
//         Mapping: OptionMap{
//             1423:	{105},
//             1424:	{102},
//             1425:	{103},
//             1426:	{104},
//             1427:	{101},
//             1428:	{106},
//             1429:	{1378},
//             1430:	{107},
//         },
//     },
//     "Gender": MappingSet{
//         YouthQuestionId: 83,
//         GuideQuestionId: 24,
//         Mapping: OptionMap{
//             1431:	{123},
//             1432:	{124},
//             1433:	{125},
//         },
//     },
//     "Religion": MappingSet{
//         YouthQuestionId: 85,
//         GuideQuestionId: 22,
//         Mapping: OptionMap{
//             1439:	{109},
//             1440:	{110},
//             1441:	{111},
//             1442:	{112},
//             1443:	{113},
//             1444:	{108},
//             1445:	{115},
//         },
//     },
// }