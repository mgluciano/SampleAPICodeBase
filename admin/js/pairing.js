$(document).ready(function(){
    
    $(document).on("click", ".popover #pop-cancel", function(){
        $(this).parents(".popover").popover('hide');
    });
    $('body').on('click', function (e) {
        $('[data-toggle-action=popover]').each(function () {
            var $this = $(this);
            // hide any open popovers when the anywhere else in the body is clicked
            if (!$this.is(e.target) && $this.has(e.target).length === 0 && $('.popover').has(e.target).length === 0) {
                $this.find('[data-toggle-target=popover]').popover('hide');
            }
        });
    });

    $('#pairing-list-body').on('show.bs.collapse', '.detail-block', function (e) {
        console.log('show.bs.collapse', e, this);
        var $this = $(this);
        var youthId = $this.data('youthid');
        showGuideList(youthId, $this);
    });

    $('#pairing-list-body').on('click', '.manual-btn-container', function(e) {
        let $this = $(this);
        console.log('click on manual-btn-container', $this);
        showManualSelectPopover($this.find('.btn-select-manual'), $this.data('youthid'));
    })

    $('#pairing-list-body').on('shown.bs.popover', '.btn-select-manual', function (e) {
        console.log('show.bs.popover', e, this);
        var $this = $(this);
        console.log('show.bs.popover $this', $this);
        $('.selectpicker').selectpicker({
            title: "Choose a guide",
            liveSearchPlaceholder: 'Type a guide name..'
        });
    });

    $('#match-details-modal').on('show.bs.modal', function (event) {
        var $button = $(event.relatedTarget) // Button that triggered the modal
        var guideId = $button.data('guideid') // Extract info from data-* attributes
        var youthId = $button.data('youthid') // Extract info from data-* attributes

        var $modal = $(this);
        showMatchDetail($modal, youthId, guideId);
    });

    

    $('#pairing-list-body').on('click', '.btn-select', function(e){
        var $button = $(this)
        var $row = $button.parent();
        var guideId = $button.data('guideid');
        var youthId = $button.data('youthid');
        $button.attr('disabled', true);
        selectPair(youthId, guideId, false)
            .then(function(){
                loadMatches(+youthId);
                // $button.attr('disabled', false);
                // $button.addClass('d-none');
                // $row.find('.btn-remove').removeClass('d-none');
            });
    });

    $('#pairing-list-body').on('click', '.btn-remove', function(e){
        var $button = $(this);
        var $row = $button.parent();
        var guideId = $button.data('guideid');
        var youthId = $button.data('youthid');
        $button.attr('disabled', true);
        removePair(youthId, guideId, false)
            .then(function(){
                loadMatches(+youthId);
                // $button.attr('disabled', false);
                // $button.addClass('d-none');
                // $row.find('.btn-select').removeClass('d-none');
            });
    })

    getYouthList();

});

function handleAjaxError(xhr) {
    if(xhr.status == 403) {
        window.location.href = "/loginform.html"
    } else {
        // show error
        if(xhr.status == 0) {
            return showError("Could not reach the server.");
        }
        if(xhr.responseText) {
            return showError("An error occurred! "+xhr.responseText);
        }
        showError("An error occurred! please try reloading the page.");
    }
}

function showError(message){
    $('#error-message').text(message).slideDown(500, function(){
        setTimeout(function(){
            $('#error-message').fadeOut(500);
        }, 3000);
    });
}

var PAIRS = {};
var OPTIONS = null;
var GUIDES = [];

function readCookie(name) {
    var nameEQ = name + "=";
    var ca = document.cookie.split(';');
    for(var i=0;i < ca.length;i++) {
        var c = ca[i];
        while (c.charAt(0)==' ') c = c.substring(1,c.length);
        if (c.indexOf(nameEQ) == 0) return c.substring(nameEQ.length,c.length);
    }
    return null;
}

function getAuthorization(){
    return ;
}

function loadGuideList() {
    return $.get(api_domain+'/pairing/guide/list?Authorization='+readCookie('session'))
        .then(function(response){
            GUIDES = response.data || [];
        }, function(xhr){
            console.error("Error while loading guides", xhr);
            handleAjaxError(xhr);
        });
}
loadGuideList();

function getYouthList() {
    return $.get(api_domain+'/pairing/youth/list?Authorization='+readCookie('session'))
        .then(function(response){
            showPairingList(response.data || []);
        }, function(xhr){
            handleAjaxError(xhr);
        });
}

function getMatchingGuides(youthId) {
    return new Promise(function(resolve, reject){
        if(PAIRS[youthId]) {
            resolve(PAIRS[youthId]);
        } else {
            return $.get(api_domain+'/pairing/list?youthid='+youthId+'&Authorization='+readCookie('session'))
                .then(function(response){
                    PAIRS[youthId] = response.data || [];
                    resolve(PAIRS[youthId]);
                }, function(xhr){
                    handleAjaxError(xhr);
                    reject(xhr);
                });
        }
    });
}

function getOptionsList() {
    return new Promise(function(resolve, reject){
        if(OPTIONS) {
            resolve(OPTIONS);
        } else {
            return $.get(api_domain+'/options/list?Authorization='+readCookie('session'))
                .then(function(response){
                    var data = response.data || {};

                    OPTIONS = {};
                    OPTIONS = Object.assign(OPTIONS, data['guide'] || {});
                    OPTIONS = Object.assign(OPTIONS, data['youth'] || {});

                    resolve(OPTIONS);
                }, function(xhr){
                    handleAjaxError(xhr);
                    reject(xhr);
                });
        }
    });
}
getOptionsList();

function getMatchingGuide(youthId, guideId) {
   return (PAIRS[youthId] || []).find(guide => guide.GuideId == guideId); 
}

function showPairingList(pairs) {
    console.log("showPairingList", pairs)
    var $container = $('#pairing-list-body');
    $container.html('');
    pairs.map(function(pair) {
        appendPair(pair);
    });
}

function appendPair(data) {
    var $container = $('#pairing-list-body');
    var guides = (data.Guides && data.Guides.length) ? data.Guides.join(', ') : 'NA';
    var html = ''+
        '<div class="row" id="youth-row-'+data.Id+'">'+
            '<div class="col-md-8">'+
                '<div class="row">'+
                    '<div class="col-md-3">'+data.FirstName+' '+data.LastName+'</div>'+
                    '<div class="col-md-3">'+data.Created+'</div>'+
                    '<div class="col-md-2 assigned-status">'+(data.PairingStatus || 'Unassigned')+'</div>'+
                    '<div class="col-md-4 guide-names">'+guides+'</div>'+
                '</div>'+
            '</div>'+
            '<div class="col-md-4">'+
                '<div class="row">'+
                    '<div class="col-md-6">'+(data.Goals || []).join(', ')+'</div>'+
                    '<div class="col-md-6 clickable" data-toggle="collapse" data-target="#matches-'+data.Id+'">View Matches '+
                        '<svg width="1em" height="1em" viewBox="0 0 16 16" class="bi bi-chevron-down" fill="currentColor" xmlns="http://www.w3.org/2000/svg">'+
                            '<path fill-rule="evenodd" d="M1.646 4.646a.5.5 0 0 1 .708 0L8 10.293l5.646-5.647a.5.5 0 0 1 .708.708l-6 6a.5.5 0 0 1-.708 0l-6-6a.5.5 0 0 1 0-.708z"/>'+
                        '</svg>'+
                    '</div>'+
                '</div>'+
            '</div>'+
        '</div>'+
        '<div class="collapse container detail-block" id="matches-'+data.Id+'" data-youthid="'+data.Id+'" data-parent="#pairing-list-body" data-info-loaded="false">Loading...</div>'+
        // pairDetailHtml(data)+
        '<hr color="#BDBDBD"/>';
    $container.append($(html));
}

function showGuideList(youthId, $container) {
    console.log('showGuideList', youthId);
    var html = ''+
        // '<div class="collapse container" id="matches-'+data.Id+'" data-parent="#pairing-list-body">'+
            '<div><span class="font-weight-thick">Matches</span><span data-toggle-action="popover" data-youthid="'+youthId+'" class="manual-btn-container"><svg class="btn-plus" width="1em" height="1em" viewBox="0 0 16 16" class="bi bi-plus-circle" fill="currentColor" xmlns="http://www.w3.org/2000/svg">'+
                '<path fill-rule="evenodd" d="M8 3.5a.5.5 0 0 1 .5.5v4a.5.5 0 0 1-.5.5H4a.5.5 0 0 1 0-1h3.5V4a.5.5 0 0 1 .5-.5z"/>'+
                '<path fill-rule="evenodd" d="M7.5 8a.5.5 0 0 1 .5-.5h4a.5.5 0 0 1 0 1H8.5V12a.5.5 0 0 1-1 0V8z"/>'+
                '<path fill-rule="evenodd" d="M8 15A7 7 0 1 0 8 1a7 7 0 0 0 0 14zm0 1A8 8 0 1 0 8 0a8 8 0 0 0 0 16z"/>'+
                '</svg><a tabindex="0" data-toggle-target="popover" class="btn-select-manual" role="button">  Select Manually</a>'+
                '</span>'+
            '</div>'+
            '<div class="d-none">'+
                '<div class="form-group">'+
                    '<input type="text" class="form-control" placeholder="Search"/>'+
                '</div>'+
                '<div class="btn btn-primary" id="pop-assign">Assign</div>'+
                '<div class="btn btn-primary" id="pop-cancel">Cancel</div>'+
            '</div>'+
            '<hr color="#6E6E6E" class="hr1"/>'+
            '<div class="row selcted-match-only">'+
                '<div class="col-md-12 font-weight-thick">Assigned Guides</div>'+
            '</div>'+
            '<hr color="#BDBDBD" class="selcted-match-only"/>'+
            '<div class="match-container selcted-match-only" id="selcted-match-container-'+youthId+'"></div>'+
            '<hr color="#6E6E6E" class="hr1 selcted-match-only"/>'+
            '<div class="row">'+
                '<div class="col-md-12 font-weight-thick">Top 10 Matches<span class="checkbox">'+
                    '<label class="mr-5"><input type="checkbox" value="" class="filter must-have" onchange="loadMatches('+youthId+')"/>  Must Have</label>'+
                    '<label><input type="checkbox" value="" class="filter must-not-have" onchange="loadMatches('+youthId+')"/>  Must Not Have</label>'+
                    '</span>'+
                '</div>'+
            '</div>'+
            '<hr color="#BDBDBD"/>'+
            '<div class="match-container" id="match-container-'+youthId+'"><div class="text-center">Loading...</div></div>';
        // '</div>';
    $container.html(html);
    loadMatches(youthId);
}

function loadMatches(youthId){
    console.log('loadMatches', youthId);
    let $detailBlock = $('#matches-'+youthId);
    getMatchingGuides(youthId)
        .then(function(data){
            var mustHave = $detailBlock.find('.filter.must-have').is(':checked');
            var mustNotHave = $detailBlock.find('.filter.must-not-have').is(':checked');
            let [selected, topTen] = filterMatches(data, mustHave, mustNotHave);
            console.log("MatchingGuides", selected, topTen, data);
            let $topTenContainer = $('#match-container-'+youthId);
            let $selectedContainer = $('#selcted-match-container-'+youthId);
            if(selected.length) {
                $selectedContainer.html('');
                $('.selcted-match-only').removeClass('d-none');
                $selectedContainer.append(
                    selected.map(function(match){
                        return matchRow(youthId, match);
                    }).join('<hr color="#F0F0F0"/>')
                );
            } else {
                $('.selcted-match-only').addClass('d-none');
            }
            $topTenContainer.html('');
            if(topTen.length) {
                $topTenContainer.append(
                    topTen.map(function(match){
                        return matchRow(youthId, match);
                    }).join('<hr color="#F0F0F0"/>')
                );
            } else {
                $topTenContainer.html('<div class="text-center">No matches found</div>');
            }
        });
}

function filterMatches(matches, mustHave, mustNotHave) {
    // filter match 0%
    var matchCount = 0;
    var topTen = matches.filter((match, i) => {
        if(matchCount >= 10) {
            return false;
        }
        if(!match.MatchPercent) {
            return false;
        }
        if(mustHave && !match.MustHaveFilters.Pass) {
            return false;
        }
        if(mustNotHave && !match.MustNotHaveFilters.Pass) {
            return false;
        }
        matchCount++;
        return true;
    });
    let selected = matches.filter(m => m.Selected);
    let notSelected = topTen.filter(m => !m.Selected);

    return [selected, notSelected]
}

function matchRow(youthId, match) {
    var matchPercent = Math.round(match.MatchPercent);
    var html = ''+
        '<div class="row">'+
            '<div class="col-md-3">'+match.GuideName+'</div>'+
            '<div class="col-md-5" id="bars">'+
                '<p>'+matchPercent+'% Match</p>'+
                '<div class="progress" style="height:6px;width:250px">'+
                    '<div class="progress-bar" role="progressbar" style="width: '+matchPercent+'%" aria-valuenow="98" aria-valuemin="80" aria-valuemax="100"></div>'+
                '</div>'+
            '</div>'+
            '<div class="col-md-2"><a href="#match-details-modal" data-toggle="modal" data-keyboard="true" data-youthid="'+youthId+'" data-guideid="'+match.GuideId+'">Details</a></div>'+
            '<div class="col-md-2">'+
                '<button type="button" class="btn btn-select '+(match.Selected?'d-none':'')+'" data-youthid="'+youthId+'" data-guideid="'+match.GuideId+'">Select</button>'+
                '<button type="button" class="btn btn-remove '+(match.Selected?'':'d-none')+'" data-youthid="'+youthId+'" data-guideid="'+match.GuideId+'">Remove</button>'+
            '</div>'+
        '</div>';
    return html;
}

function showMatchDetail($modal, youthId, guideId) {
    var match = getMatchingGuide(youthId, guideId);
    console.log('match', youthId, guideId, match);

    $matchlist = $modal.find('.match-attributes');
    $filterlist = $modal.find('.match-filters');

    $matchlist.html('<div class="text-center">Loading...</div>');
    $filterlist.html('<div class="text-center">Loading...</div>');

    getOptionsList().then(function(options) {
        console.log('options', options);

        let attributes = ['HobbiesEnjoyed', 'HobbiesToTry', 'Careers', 'Skills'];
        let attributeTitles = {
            'HobbiesEnjoyed': 'Hobbies Enjoyed', 
            'HobbiesToTry': 'Hobbies To Try', 
            'Careers': 'Careers', 
            'Skills': 'Skills'
        };

        $matchlist.html('');
        var matchingOptionsCount = 0;
        var totalOptionsCount = 0;
        attributes.map((attribute) => {
            let result = getMatchAttributesRowHtml(match, attribute, attributeTitles[attribute] || "", options);
            $matchlist.append(result[0]);
            matchingOptionsCount += result[1];
            totalOptionsCount += result[2];
        });
        $matchlist.append(getMatchingSetsResultRowHtml(matchingOptionsCount, totalOptionsCount));

        // Filters section
        // Must Haves
        $filterlist.html('');
        $filterlist.append(getFiltersRowHtml(match.MustHaveFilters, 'Must Have', options));
        // Must NOT Haves
        $filterlist.append(getFiltersRowHtml(match.MustNotHaveFilters, 'Must Not Have', options));
    });
}

function getMatchAttributesRowHtml(match, attribute, title, options) {
    let guideHobbies = getMatchOptionsHtml(
        options, 
        match.MatchingSets[attribute].GuideOptionIds,
        match.MatchingSets[attribute].GuideMatchingOptionIds,
        match.MatchingSets[attribute].GuideFreeForm
    );

    let youthHobbies = getMatchOptionsHtml(
        options, 
        match.MatchingSets[attribute].YouthOptionIds,
        match.MatchingSets[attribute].YouthMatchingOptionIds,
        match.MatchingSets[attribute].YouthFreeForm
    );
    let matchCount = (match.MatchingSets[attribute].YouthMatchingOptionIds || []).length;
    let totalCount = (match.MatchingSets[attribute].YouthOptionIds || []).length;
    return [''+
        '<div class="row bordered">'+
            '<div class="col-md-2">'+title+'</div>'+
            '<div class="col-md-4" class="hobbies guide">'+guideHobbies+'</div>'+
            '<div class="col-md-4" class="hobbies youth">'+youthHobbies+'</div>'+
            '<div class="col-md-2 text-center">'+(matchCount)+'/'+(totalCount)+'</div>'+
        '</div>', matchCount, totalCount];
}

function getMatchingSetsResultRowHtml(matchCount, totalCount) {
    return ''+
        '<div class="row bordered">'+
            '<div class="col-md-2"></div>'+
            '<div class="col-md-4"></div>'+
            '<div class="col-md-4"><b>Total Match</b></div>'+
            '<div class="col-md-2 text-center"><b>'+(matchCount)+'/'+(totalCount)+'</b></div>'+
        '</div>';
}

function getMatchOptionsHtml(options, optionIds, matchingOptionIds, freeText) {
    matchingOptionIds = matchingOptionIds || [];
    optionIds = optionIds || [];
    let matchingOptionsText = matchingOptionIds.map(oid => {
        return options[oid] || "";
    }).join(', ');

    let nonMatchingOptionsIds = (optionIds || []).filter(optId => matchingOptionIds.indexOf(optId) === -1);
    let nonMatchingOptionsText = nonMatchingOptionsIds.map(oid => {
        return options[oid] || "";
    }).join(', ');

    var html = '';

    if(matchingOptionsText.length && nonMatchingOptionsText.length) {
        matchingOptionsText += ', ';
    }

    html += '<span class="matching">'+matchingOptionsText+'</span>';
    html += '<span class="no-match">'+nonMatchingOptionsText+'</span>';
    if(freeText && freeText.length) {
        html += '<br/>Others: <span class="no-match">'+freeText+'</span>';
    }

    return html;
}

function getFiltersRowHtml(filter, title, options) {
    let filterParameters = ['Age', 'Gender', 'Ethnicity', 'Religion'];
    var youthFilterOptions = filterParameters.map(parameter => {
        let filterSet = filter.FilterSets.find(el => el.Parameter === parameter);
        return getYouthFilterOptionsHtml(options, filterSet, parameter);
    });

    var guideFilterOptions = filterParameters.map(parameter => {
        let filterSet = filter.FilterSets.find(el => el.Parameter === parameter);
        return getGuideFilterOptionsHtml(options, filterSet, parameter);
    });

    let youthFilterOptionsText = youthFilterOptions.join('<br/>');
    let guideFilterOptionsText = guideFilterOptions.join('<br/>');
    return ''+
        '<div class="row bordered">'+
            '<div class="col-md-2">'+title+'</div>'+
            '<div class="col-md-4">'+guideFilterOptionsText+'</div>'+
            '<div class="col-md-4">'+youthFilterOptionsText+'</div>'+
            '<div class="col-md-2 text-center">'+(filter.Pass?'Pass':'Fail')+'</div>'+
        '</div>';
}

function getMatchesResultRow() {

}

function getYouthFilterOptionsHtml(options, filterSet, parameter) {
    if(!filterSet || !filterSet.YouthOptionIds || !filterSet.YouthOptionIds.length) {
        return parameter + ': No Preference';
    }

    var optionsText = filterSet.YouthOptionIds.map((optId) => {
        if(optId == filterSet.MatchingYouthOptionId) {
            return '<span class="matching">'+(options[optId] || '')+'</span>';
        }
        return '<span class="no-match">'+(options[optId] || '')+'</span>';
    }).join(', ');

    return parameter + ': ' + optionsText;
}

function getGuideFilterOptionsHtml(options, filterSet, parameter) {
    if(!filterSet 
        || (!filterSet.GuideAttribute 
            && (!filterSet.GuideOptionIds || !filterSet.GuideOptionIds.length)
        )
    ) {
        return parameter + ': -- ';
    }

    var optionsText = filterSet.GuideAttribute || (filterSet.GuideOptionIds.map((optId) => {
        if(optId == filterSet.MatchingGuideOptionId) {
            return '<span class="matching">'+(options[optId] || '')+'</span>';
        }
        return '<span class="no-match">'+(options[optId] || '')+'</span>';
    }).join(', '));

    return parameter + ': ' + optionsText;
}

// selection
function selectPair(youthId, guideId, manual) {
    let data = {
        'youthid': youthId,
        'guideid': guideId,
        'manual': manual
    }
    return $.post(api_domain+'/pairing/select?Authorization='+readCookie('session'), data)
        .then(function(response){
            if(response.success) {
                console.log("Selected", response);
                setPairSelected(youthId, guideId, true);
            } else {
                console.error("Could not select pair", response);
                showError("Could not select pair. "+(response.message || ""));
            }
            return response;
        }, function(xhr){
            console.error("Failed to select pair", xhr);
            handleAjaxError(xhr);
        });
}

function removePair(youthId, guideId) {
    let data = {
        'youthid': youthId,
        'guideid': guideId,
    }
    return $.post(api_domain+'/pairing/remove?Authorization='+readCookie('session'), data)
        .then(function(response){
            if(response.success) {
                console.log("Pair removed", response);
                setPairSelected(youthId, guideId, false);
            } else {
                console.error("Could not remove pair", response);
                showError("Could not remove pair. "+(response.message || ""));
            }
            return response;
        }, function(xhr){
            console.error("Failed to remove pair", xhr);
            handleAjaxError(xhr);
        });
}

function assignGuideManually(e){
    var $this = $(e.target);
    var $select = $this.parent().find('.selectpicker');
    var guideId = $select.val();
    var youthId = $this.data('youthid');

    if(! guideId) {
        console.log("No guide selected");
        return false;
    }
    console.log("Assign guide", guideId, "to youth", youthId);
    selectPair(youthId, guideId, true)
        .then(function(response){
            hideManualSelectPopover();
            loadMatches(youthId);
        });
}

function setPairSelected(youthId, guideId, selected) {
    var guide = (PAIRS[youthId] || []).find(g => g.GuideId == guideId)
    if(guide) {
        guide.Selected = selected;
    } else {
        console.error("setPairSelected: guide not found for youth", youthId, "guide", guideId);
    }
    updatePairingStatusForYouthRow(youthId);
}

function updatePairingStatusForYouthRow(youthId) {
    let $row = $('#youth-row-'+youthId);
    let matches = (PAIRS[youthId] || []).filter(g => g.Selected);
    if(matches.length) {
        $row.find('.guide-names').text(matches.map(g => g.GuideName).join(', '));
        $row.find('.assigned-status').text('Assigned');
    } else {
        $row.find('.guide-names').text('NA');
        $row.find('.assigned-status').text('Unassigned');
    }
}

function showManualSelectPopover($btn, youthId) {
    console.log('showManualSelectPopover', youthId, $btn);
    // $('[data-toggle=popover]').popover({
    $btn.popover({
        trigger: 'manual',
        container:'body',
        placement: 'bottom',
        html:true,
        sanitize: false,
        content: function(){
            return ''+
                '<div>'+
                    '<select class="selectpicker" data-live-search="true">'+
                        (GUIDES.map(function(g){
                            return '<option value="'+g.Id+'">'+g.FirstName+' '+g.LastName+'</option>';
                        }).join(''))+
                    '</select>'+
                    // '<div class="form-group">'+
                    //     '<input type="text" class="form-control" placeholder="Search"/>'+
                    // '</div>'+
                    '<div class="btn btn-primary" id="pop-assign" data-youthid="'+youthId+'" onclick="assignGuideManually(event);">Assign</div>'+
                    '<div class="btn btn-primary" id="pop-cancel">Cancel</div>'+
                '</div>';
        },
        template: '<div class="popover" role="tooltip"><div class="arrow"></div><div class="popover-body"></div></div>'
    });
    $btn.popover('show');
    // $('.selectpicker').selectpicker();
}

function hideManualSelectPopover() {
    $('.btn-select-manual').popover('hide');
}
