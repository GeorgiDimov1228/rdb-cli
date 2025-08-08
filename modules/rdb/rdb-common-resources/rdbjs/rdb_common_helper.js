export class RdbCommonHelper {
    constructor(data) {
        this.app = data.app;
    }

    rdbNotify(text, conf) {
        let html;
        if (conf.className == 'error') {
            html = this.app.settings.templates.common_layouts_notification_error;
        }
        if (conf.className == 'info') {
            html = this.app.settings.templates.common_layouts_notification_info;
        }
        html = html.replace('#text#', text);
        $('#rdb-notifications').append(html);
        if (conf.className == 'error') {
            $('.side-close-btn[data="notification-error"]').click({helper: this}, this.rdbButtonClick);
        }
        if (conf.className == 'info') {
            $('.side-close-btn[data="notification-info"]').click({helper: this}, this.rdbButtonClick);
        }
    }

    rdbInfo(event) {
        let html;
        html = event.data.helper.app.settings.templates.common_layouts_side_info;
        html = html.replace('#text#', event.data.text);
        $('body').append(html);
        $('.side-close-btn[data="side-info"]').click({helper: event.data.helper}, event.data.helper.rdbButtonClick);
    }

    rdbButtonClick(event) {
        let data, notification, info;
        data = $(this).attr('data');
        if (data === 'notification-error') {
            notification = $(this).closest('.side-error-notification');
            notification.removeClass('animate__backInDown');
            notification.addClass('animate__backOutRight');
            setTimeout(function(){
                notification.remove();
            },500);
        }
        if (data === 'notification-info') {
            notification = $(this).closest('.side-info-notification');
            notification.removeClass('animate__backInDown');
            notification.addClass('animate__backOutRight');
            setTimeout(function(){
                notification.remove();
            },500);
        }
        if (data === 'side-info') {
            info = $(this).closest('.side-info-window');
            info.removeClass('animate__backInDown');
            info.addClass('animate__backOutRight');
            setTimeout(function(){
                info.remove();
            },500);
        }
    }

    async loadCommonParamOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/params",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].code, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });                       
    }

    async loadCommonParamItemOptions(control, param_code, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/param_items",
            type: "GET",
            data: {
                param_code: param_code,
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].value, result.data[key].number));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });                       
    }

    async loadEntityGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/entity_groups",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadQueueOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/queues",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadQueueSlotOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/queue_slots",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadCountryOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/countries",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });                       
    }

    async loadRegionTypeOptions(control, country_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((country_id === undefined)||(country_id === null)||(country_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/common/region_types",
            type: "GET",
            data: {
                country_id: country_id,
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    async loadCityTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/city_types",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].code, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });                       
    }

    async loadDistrictTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/district_types",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].code, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });                       
    }

    async loadCityOptions(control, country_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((country_id === undefined)||(country_id === null)||(country_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/common/cities",
            type: "GET",
            data: {
                country_id: country_id,
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    async loadCityRegionOptions(control, region_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((region_id === undefined)||(region_id === null)||(region_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/common/cities",
            type: "GET",
            data: {
                region_id: region_id,
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    async loadRegionOptions(control, country_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((country_id === undefined)||(country_id === null)||(country_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/common/regions",
            type: "GET",
            data: {
                country_id: country_id,
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    async loadDistrictOptions(control, city_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((city_id === undefined)||(city_id === null)||(city_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/common/districts",
            type: "GET",
            data: {
                city_id: city_id,
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    async loadUserProfileOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/user_profiles",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadCompanyProfileOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/company_profiles",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadSiteClassOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/site_classes",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].code, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadSystemLogOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/system_log",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].log_msg, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadApiTokenOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/api_tokens",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadLoginLogOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/login_log",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].login_log_name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadSupportTicketOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/support_tickets",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].support_ticket_name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadSkillGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/skill_groups",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });    
    }

    async loadSkillOptions(control, skill_group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((skill_group_id === undefined)||(skill_group_id === null)||(skill_group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/common/skills",
            type: "GET",
            data: {
                skill_group_id: skill_group_id,
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    async loadSiteGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/site_groups",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });    
    }

    async loadUserOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/users",
            type: "GET",
            data: {
                order: 'email',
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('--All--', ''));
                    $(control).append(new Option('--Empty--', 'null'));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].email, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadModelOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/models",
            type: "GET",
            data: {
                order: 'name',
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadModelDefaultExportsOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/models",
            type: "GET",
            data: {
                default_exports_on: true,
                order: 'name',
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadModelParamsOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/models",
            type: "GET",
            data: {
                params_on: true,
                order: 'name',
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadModelCommandsOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/models",
            type: "GET",
            data: {
                commands_on: true,
                order: 'name',
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadModelParamTemplatesOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/models",
            type: "GET",
            data: {
                param_templates_on: true,
                order: 'name',
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadOrgOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/orgs",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadUserOrgOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/user_orgs",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].user_org_name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadOrgSupportOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/org_support",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].org_support_name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadCommandOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/commands",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadUserCommandOptions(control, user_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((user_id === undefined)||(user_id === null)||(user_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/common/user_commands",
            type: "GET",
            data: {
                user_id: user_id,
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadUserCommandParamOptions(control, user_command_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((user_command_id === undefined)||(user_command_id === null)||(user_command_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/common/user_command_params",
            type: "GET",
            data: {
                user_command_id: user_command_id,
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].code, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadParamTemplateOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/param_templates",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    async loadMenuItemOptions(control, master_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((master_id === undefined)||(master_id === null)||(master_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/common/menu_items",
            type: "GET",
            data: {
                master_id: master_id,
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    async loadMenuGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/menu_items",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                master_id: 'null'
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);    
                    } else {
                        $(control).val('');    
                    }    
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });                       
    }

    async loadRolesOptions(control, selected_options) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/roles",
            type: "GET",
            data: {
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control).html('');
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].display_name, result.data[key].id));
                    }
                    $(control).val(selected_options);    
                    $(control).selectpicker();
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    async loadRoleOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/common/roles",
            type: "GET",
            data: {
                order: "name",
                limit: 0,
                raw: 1
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            success: function(result){
                if (result.status == 'ok') {
                    $(control+' option').remove();
                    $(control).append(new Option('', ''));
                    for (key in result.data) {
                        $(control).append(new Option(result.data[key].display_name, result.data[key].id));
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val('');
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });
    }

    editRolePermissions(params) {
        let key, gkey, html, form_id, result;
        form_id = params.form_id;
        result = params.result;
        for (gkey in result) {
            html = this.app.settings.templates.common_role_group;
            html = html.replace(new RegExp('#group_id#', 'g'), result[gkey].id);
            html = html.replace(new RegExp('#group_name#', 'g'), result[gkey].name_translated);
            $('#'+form_id+'_form .block-permissions').append(html);
            for (key in result[gkey].items) {
                html = this.app.settings.templates.common_role_item;
                html = html.replace(new RegExp('#item_id#', 'g'), result[gkey].items[key].id);
                html = html.replace(new RegExp('#item_name#', 'g'), result[gkey].items[key].name_translated);
                html = html.replace(new RegExp('#item_url#', 'g'), result[gkey].items[key].url);
                html = html.replace(new RegExp('#create_permission_code#', 'g'), result[gkey].items[key].code + '_create');
                html = html.replace(new RegExp('#read_permission_code#', 'g'), result[gkey].items[key].code + '_read');
                html = html.replace(new RegExp('#update_permission_code#', 'g'), result[gkey].items[key].code + '_update');
                html = html.replace(new RegExp('#delete_permission_code#', 'g'), result[gkey].items[key].code + '_delete');
                html = html.replace(new RegExp('#show_permission_code#', 'g'), result[gkey].items[key].code + '_show');
                html = html.replace(new RegExp('#execute_permission_code#', 'g'), result[gkey].items[key].code + '_execute');
                if (result[gkey].items[key].create_permission == 1) {
                    html = html.replace(new RegExp('#create_checked#', 'g'), 'checked');
                } else {
                    html = html.replace(new RegExp('#create_checked#', 'g'), '');
                }
                if (result[gkey].items[key].read_permission == 1) {
                    html = html.replace(new RegExp('#read_checked#', 'g'), 'checked');
                } else {
                    html = html.replace(new RegExp('#read_checked#', 'g'), '');
                }
                if (result[gkey].items[key].update_permission == 1) {
                    html = html.replace(new RegExp('#update_checked#', 'g'), 'checked');
                } else {
                    html = html.replace(new RegExp('#update_checked#', 'g'), '');
                }
                if (result[gkey].items[key].delete_permission == 1) {
                    html = html.replace(new RegExp('#delete_checked#', 'g'), 'checked');
                } else {
                    html = html.replace(new RegExp('#delete_checked#', 'g'), '');
                }
                if (result[gkey].items[key].show_permission == 1) {
                    html = html.replace(new RegExp('#show_checked#', 'g'), 'checked');
                } else {
                    html = html.replace(new RegExp('#show_checked#', 'g'), '');
                }
                if (result[gkey].items[key].execute_permission == 1) {
                    html = html.replace(new RegExp('#execute_checked#', 'g'), 'checked');
                } else {
                    html = html.replace(new RegExp('#execute_checked#', 'g'), '');
                }
                $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"]').append(html);
                $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"] [data-item-id="' + result[gkey].items[key].id + '"] .check-role-item').click({form_id: form_id, group_id: result[gkey].id, item_id: result[gkey].items[key].id}, this.checkRoleItem);
                $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"] [data-item-id="' + result[gkey].items[key].id + '"] .uncheck-role-item').click({form_id: form_id, group_id: result[gkey].id, item_id: result[gkey].items[key].id}, this.uncheckRoleItem);
                if (result[gkey].items[key].create == 0) {
                    $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"] [data-item-id="' + result[gkey].items[key].id + '"] .permission-create').prop('disabled', true).removeClass('permission-checkbox');
                }
                if (result[gkey].items[key].read == 0) {
                    $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"] [data-item-id="' + result[gkey].items[key].id + '"] .permission-read').prop('disabled', true).removeClass('permission-checkbox');
                }
                if (result[gkey].items[key].update == 0) {
                    $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"] [data-item-id="' + result[gkey].items[key].id + '"] .permission-update').prop('disabled', true).removeClass('permission-checkbox');
                }
                if (result[gkey].items[key].delete == 0) {
                    $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"] [data-item-id="' + result[gkey].items[key].id + '"] .permission-delete').prop('disabled', true).removeClass('permission-checkbox');
                }
                if (result[gkey].items[key].show == 0) {
                    $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"] [data-item-id="' + result[gkey].items[key].id + '"] .permission-show').prop('disabled', true).removeClass('permission-checkbox');
                }
                if (result[gkey].items[key].execute == 0) {
                    $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"] [data-item-id="' + result[gkey].items[key].id + '"] .permission-execute').prop('disabled', true).removeClass('permission-checkbox');
                }
            }
            $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"] .check-role-group').click({form_id: form_id, group_id: result[gkey].id}, this.checkRoleGroup);
            $('#'+form_id+'_form .block-permissions [data-group-id="' + result[gkey].id + '"] .uncheck-role-group').click({form_id: form_id, group_id: result[gkey].id}, this.uncheckRoleGroup);
        }
    }

    async newRolePermissions(params) {
        let key, gkey, html, form_id;
        form_id = params.form_id;
        $.ajax({
            url: this.app.api_base + "/common/roles/permissions_grouped",
            type: "GET",
            data: {
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            context: this,
            success: function(result){
                if (result.status == 'ok') {
                    for (gkey in result.data.permissions_grouped) {
                        html = this.app.settings.templates.common_role_group;
                        html = html.replace(new RegExp('#group_id#', 'g'), result.data.permissions_grouped[gkey].id);
                        html = html.replace(new RegExp('#group_name#', 'g'), result.data.permissions_grouped[gkey].name_translated);
                        $('#'+form_id+'_form .block-permissions').append(html);
                        for (key in result.data.permissions_grouped[gkey].items) {
                            html = this.app.settings.templates.common_role_item;
                            html = html.replace(new RegExp('#item_id#', 'g'), result.data.permissions_grouped[gkey].items[key].id);
                            html = html.replace(new RegExp('#item_name#', 'g'), result.data.permissions_grouped[gkey].items[key].name_translated);
                            html = html.replace(new RegExp('#create_permission_code#', 'g'), result.data.permissions_grouped[gkey].items[key].code + '_create');
                            html = html.replace(new RegExp('#read_permission_code#', 'g'), result.data.permissions_grouped[gkey].items[key].code + '_read');
                            html = html.replace(new RegExp('#update_permission_code#', 'g'), result.data.permissions_grouped[gkey].items[key].code + '_update');
                            html = html.replace(new RegExp('#delete_permission_code#', 'g'), result.data.permissions_grouped[gkey].items[key].code + '_delete');
                            html = html.replace(new RegExp('#show_permission_code#', 'g'), result.data.permissions_grouped[gkey].items[key].code + '_show');
                            html = html.replace(new RegExp('#execute_permission_code#', 'g'), result.data.permissions_grouped[gkey].items[key].code + '_execute');
                            html = html.replace(new RegExp('#create_checked#', 'g'), '');
                            html = html.replace(new RegExp('#read_checked#', 'g'), '');
                            html = html.replace(new RegExp('#update_checked#', 'g'), '');
                            html = html.replace(new RegExp('#delete_checked#', 'g'), '');
                            html = html.replace(new RegExp('#show_checked#', 'g'), '');
                            html = html.replace(new RegExp('#execute_checked#', 'g'), '');
                            $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"]').append(html);
                            $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"] [data-item-id="' + result.data.permissions_grouped[gkey].items[key].id + '"] .check-role-item').click({form_id: form_id, group_id: result.data.permissions_grouped[gkey].id, item_id: result.data.permissions_grouped[gkey].items[key].id}, this.checkRoleItem);
                            $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"] [data-item-id="' + result.data.permissions_grouped[gkey].items[key].id + '"] .uncheck-role-item').click({form_id: form_id, group_id: result.data.permissions_grouped[gkey].id, item_id: result.data.permissions_grouped[gkey].items[key].id}, this.uncheckRoleItem);
                            if (result.data.permissions_grouped[gkey].items[key].create == 0) {
                                $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"] [data-item-id="' + result.data.permissions_grouped[gkey].items[key].id + '"] .permission-create').prop('disabled', true).removeClass('permission-checkbox');
                            }
                            if (result.data.permissions_grouped[gkey].items[key].read == 0) {
                                $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"] [data-item-id="' + result.data.permissions_grouped[gkey].items[key].id + '"] .permission-read').prop('disabled', true).removeClass('permission-checkbox');
                            }
                            if (result.data.permissions_grouped[gkey].items[key].update == 0) {
                                $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"] [data-item-id="' + result.data.permissions_grouped[gkey].items[key].id + '"] .permission-update').prop('disabled', true).removeClass('permission-checkbox');
                            }
                            if (result.data.permissions_grouped[gkey].items[key].delete == 0) {
                                $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"] [data-item-id="' + result.data.permissions_grouped[gkey].items[key].id + '"] .permission-delete').prop('disabled', true).removeClass('permission-checkbox');
                            }
                            if (result.data.permissions_grouped[gkey].items[key].show == 0) {
                                $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"] [data-item-id="' + result.data.permissions_grouped[gkey].items[key].id + '"] .permission-show').prop('disabled', true).removeClass('permission-checkbox');
                            }
                            if (result.data.permissions_grouped[gkey].items[key].execute == 0) {
                                $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"] [data-item-id="' + result.data.permissions_grouped[gkey].items[key].id + '"] .permission-execute').prop('disabled', true).removeClass('permission-checkbox');
                            }
                        }
                        $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"] .check-role-group').click({form_id: form_id, group_id: result.data.permissions_grouped[gkey].id}, this.checkRoleGroup);
                        $('#'+form_id+'_form .block-permissions [data-group-id="' + result.data.permissions_grouped[gkey].id + '"] .uncheck-role-group').click({form_id: form_id, group_id: result.data.permissions_grouped[gkey].id}, this.uncheckRoleGroup);
                    }
                } else if (result.status == 'error') {
                    $.notify(result.error, {className: 'error', autoHide: false});
                } else {
                    $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status == 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    saveRolePermissions(params) {
        let permissions, form_id;
        form_id = params.form_id;
        permissions = [];
        $('#'+form_id+'_form .block-permissions .permission-checkbox:checked').each(function() {
            permissions.push($(this).val());
        });
        return permissions;
    }

    checkRoleGroup(event) {
        let form_id, group_id;
        form_id = event.data.form_id;
        group_id = event.data.group_id;
        $('#'+form_id+'_form .block-permissions [data-group-id="' + group_id + '"] .permission-checkbox').prop("checked", true);
    }
    
    uncheckRoleGroup(event) {
        let form_id, group_id;
        form_id = event.data.form_id;
        group_id = event.data.group_id;
        $('#'+form_id+'_form .block-permissions [data-group-id="' + group_id + '"] .permission-checkbox').prop("checked", false);
    }

    checkRoleItem(event) {
        let form_id, group_id, item_id;
        form_id = event.data.form_id;
        group_id = event.data.group_id;
        item_id = event.data.item_id;
        $('#'+form_id+'_form .block-permissions [data-group-id="' + group_id + '"] [data-item-id="' + item_id + '"] .permission-checkbox').prop("checked", true);
    }

    uncheckRoleItem(event) {
        let form_id, group_id, item_id;
        form_id = event.data.form_id;
        group_id = event.data.group_id;
        item_id = event.data.item_id;
        $('#'+form_id+'_form .block-permissions [data-group-id="' + group_id + '"] [data-item-id="' + item_id + '"] .permission-checkbox').prop("checked", false);
    }

    newBlockJson(params) {
        let html, key, form_id, form, block_field, edit_fields, block_code, block_suffix, field_prefix, control;
        let block_tag, block_tag_suffix, parent_block_tag_suffix;
        form_id = params.form_id;
        if (params.form !== undefined) {
            form = params.form;
        } else {
            form = this.app.forms[form_id];
        }    
        block_field = params.block_field;
        block_code = params.block_code;
        block_suffix = params.block_suffix;
        field_prefix = params.field_prefix;
        parent_block_tag_suffix = params.parent_block_tag_suffix;
        if (block_field.block_code !== undefined) {
            block_code = block_field.block_code;
        }    
        if (block_field.type == 'block') {
            block_tag = '';
            block_tag_suffix = '';
        }    
        if (block_field.type == 'blockarray') {
            block_tag = this.app.getBlockTag();
            block_tag_suffix = '_'+block_tag;
        }    
        html = this.app.settings.block_templates[block_code+block_suffix+'_edit'];
        html = html.replace(new RegExp('#field_id#', 'g'), form_id+'_'+field_prefix+block_field.code+block_tag_suffix);
        html = html.replace(new RegExp('#field_prefix#', 'g'), (field_prefix+block_field.code).replace(new RegExp('_', 'g'), '-'));
        html = html.replace(new RegExp('#blog_tag_suffix#', 'g'), block_tag_suffix.replace(new RegExp('_', 'g'), '-'));
        html = html.replace(new RegExp('#block_tag#', 'g'), block_tag);
        if (params.after_block_tag !== undefined) {
            if (params.after_block_tag == 'first') {
                $('#'+form_id+'_form .block-'+(field_prefix+block_field.code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')).prepend(html);
            } else {
                $('#'+form_id+'_form .block-'+(field_prefix+block_field.code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')+' .block-edit[data-tag="'+params.after_block_tag+'"]').after(html);
            }    
        } else {
            $('#'+form_id+'_form .block-'+(field_prefix+block_field.code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')).append(html);
        }    
        $('#'+form_id+'_form .block-'+(field_prefix+block_field.code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')+' .block-edit[data-tag="'+block_tag+'"] .rdb-button[data="block-delete"]').click({form: form}, form.rdbButtonClick);
        $('#'+form_id+'_form .block-'+(field_prefix+block_field.code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')+' .block-edit[data-tag="'+block_tag+'"] .rdb-button[data="block-add"]').click({form: form, params: params}, form.rdbButtonClick);
        $('#'+form_id+'_form .block-add-first-'+(field_prefix+block_field.code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')+':not(.bound)').addClass('bound').click({form: form, params: params}, form.rdbButtonClick);
        edit_fields = this.app.settings.blocks[block_code+block_suffix].edit_fields;
        for (key in edit_fields) {
            if ((edit_fields[key].type == 'block') || (edit_fields[key].type == 'blockarray')) {
                if (edit_fields[key].new_function !== undefined) {
                    this.app.helpers[edit_fields[key].new_helper][edit_fields[key].new_function]({
                        form_id: form_id,
                        form: form,
                        block_field: edit_fields[key],
                        block_code: block_code,
                        block_suffix: block_suffix+'_'+edit_fields[key].code,
                        field_prefix: field_prefix+block_field.code+'_',
                        parent_block_tag_suffix: block_tag_suffix
                    });
                }
            }    
        }
    }

    editBlockJson(params) {
        let html, key, bkey, form_id, form, block_field, result, edit_fields, block_code, block_suffix, field_prefix;
        let control, dependent_control, dependent_control2, dependent_control3;
        let block_tag, block_tag_suffix, parent_block_tag_suffix;
        form_id = params.form_id;
        form = this.app.forms[form_id];
        block_field = params.block_field;
        block_code = params.block_code;
        block_suffix = params.block_suffix;
        field_prefix = params.field_prefix;
        parent_block_tag_suffix = params.parent_block_tag_suffix;
        result = params.result;
        if (block_field.block_code !== undefined) {
            block_code = block_field.block_code;
        }    
        if (block_field.type == 'block') {
            block_tag = '';
            block_tag_suffix = '';
        }    
        if (block_field.type == 'blockarray') {
            block_tag = this.app.getBlockTag();
            block_tag_suffix = '_'+block_tag;
        }    
        html = this.app.settings.block_templates[block_code+block_suffix+'_edit'];
        html = html.replace(new RegExp('#field_id#', 'g'), form_id+'_'+field_prefix+block_field.code+block_tag_suffix);
        html = html.replace(new RegExp('#field_prefix#', 'g'), (field_prefix+block_field.code).replace(new RegExp('_', 'g'), '-'));
        html = html.replace(new RegExp('#blog_tag_suffix#', 'g'), block_tag_suffix.replace(new RegExp('_', 'g'), '-'));
        html = html.replace(new RegExp('#block_tag#', 'g'), block_tag);
        $('#'+form_id+'_form .block-'+(field_prefix+block_field.code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')).append(html);
        $('#'+form_id+'_form .block-'+(field_prefix+block_field.code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')+' .block-edit[data-tag="'+block_tag+'"] .rdb-button[data="block-delete"]').click({form: form}, form.rdbButtonClick);
        $('#'+form_id+'_form .block-'+(field_prefix+block_field.code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')+' .block-edit[data-tag="'+block_tag+'"] .rdb-button[data="block-add"]').click({form: form, params: params}, form.rdbButtonClick);
        $('#'+form_id+'_form .block-add-first-'+(field_prefix+block_field.code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')+':not(.bound)').addClass('bound').click({form: form, params: params}, form.rdbButtonClick);
        edit_fields = this.app.settings.blocks[block_code+block_suffix].edit_fields;
        for (key in edit_fields) {
            control = form_id+'_'+field_prefix+block_field.code+block_tag_suffix+'_'+edit_fields[key].code;
            if ((result !== undefined) && (result !== null) && (result[edit_fields[key].code] !== undefined)) {
                if (edit_fields[key].type == 'select') {
                    if (edit_fields[key].init_function !== undefined) {
                        this.app.helpers[edit_fields[key].init_helper][edit_fields[key].init_function]('#'+control, result[edit_fields[key].code]);
                    } else {
                        $('#'+control).val(result[edit_fields[key].code]);
                    }
                    if (edit_fields[key].dependent_code !== undefined) {
                        dependent_control = form_id+'_'+field_prefix+block_field.code+block_tag_suffix+'_'+edit_fields[key].dependent_code;
                        $('#'+control).change({
                            dependent_function: edit_fields[key].dependent_function,
                            dependent_helper: edit_fields[key].dependent_helper,
                            dependent_control: dependent_control,
                            app: this.app
                        }, function(event) {
                            event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), '');
                        });    
                        this.app.helpers[edit_fields[key].dependent_helper][edit_fields[key].dependent_function]('#'+dependent_control, result[edit_fields[key].code], result[edit_fields[key].dependent_code]);
                    }                            
                    if (edit_fields[key].dependent_code2 !== undefined) {
                        dependent_control2 = form_id+'_'+field_prefix+block_field.code+block_tag_suffix+'_'+edit_fields[key].dependent_code2;
                        $('#'+dependent_control).change({
                            dependent_function: edit_fields[key].dependent_function2,
                            dependent_helper: edit_fields[key].dependent_helper2,
                            dependent_control: dependent_control2,
                            app: this.app
                        }, function(event) {
                            event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), '');
                        });    
                        this.app.helpers[edit_fields[key].dependent_helper2][edit_fields[key].dependent_function2]('#'+dependent_control2, result[edit_fields[key].dependent_code], result[edit_fields[key].dependent_code2]);
                    }                            
                    if (edit_fields[key].dependent_code3 !== undefined) {
                        dependent_control3 = form_id+'_'+field_prefix+block_field.code+block_tag_suffix+'_'+edit_fields[key].dependent_code3;
                        $('#'+dependent_control2).change({
                            dependent_function: edit_fields[key].dependent_function3,
                            dependent_helper: edit_fields[key].dependent_helper3,
                            dependent_control: dependent_control3,
                            app: this.app
                        }, function(event) {
                            event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), '');
                        });    
                        this.app.helpers[edit_fields[key].dependent_helper3][edit_fields[key].dependent_function3]('#'+dependent_control3, result[edit_fields[key].dependent_code2], result[edit_fields[key].dependent_code3]);
                    }                            
                }
                if (edit_fields[key].type == 'multiselect') {
                    let options = [];
                    for (let optkey in result[edit_fields[key].code]) {
                        options.push(result[edit_fields[key].code][optkey].id);
                    }
                    this.app.helpers[edit_fields[key].init_helper][edit_fields[key].init_function]('#'+control, options);
                }
                if ((edit_fields[key].type == 'text')||(edit_fields[key].type == 'textarea')) {
                    $('#'+control).val(result[edit_fields[key].code]);
                }    
                if (edit_fields[key].type == 'readonly') {
                    $('#'+control).html(result[edit_fields[key].code]);
                }    
                if (edit_fields[key].type == 'json') {
                    let json;
                    try {
                        json = JSON.parse(result[edit_fields[key].code]);
                        if (json !== null) {
                            json = JSON.stringify(json, null, 4);
                        } else {
                            json = '';
                        }
                    } catch(e) {
                        json = 'invalid json';
                    }
                    if (json)
                    $('#'+control).html($('<pre>').text(json));
                }    
                if (edit_fields[key].type == 'checkbox') {
                    if (result[edit_fields[key].code] == 1) {
                        $('#'+control).prop('checked', true);
                    } else {
                        $('#'+control).prop('checked', false);
                    }    
                }    
            }    
            if (block_field.key_code !== undefined) {
                if (block_field.key_code == edit_fields[key].code) {
                    $('#'+control).val(params.block_key);
                }    
            }    
            if (block_field.value_code !== undefined) {
                if (block_field.value_code == edit_fields[key].code) {
                    $('#'+control).val(result);
                }    
            }    
            if (edit_fields[key].type == 'block') {
                if (edit_fields[key].edit_function !== undefined) {
                    this.app.helpers[edit_fields[key].edit_helper][edit_fields[key].edit_function]({
                        form_id: form_id,
                        block_field: edit_fields[key],
                        block_code: block_code,
                        block_suffix: block_suffix+'_'+edit_fields[key].code,
                        field_prefix: field_prefix+block_field.code+'_',
                        parent_block_tag_suffix: block_tag_suffix,
                        result: (result !== undefined) && (result !== null) ? result[edit_fields[key].code] : undefined
                    });
                }
            }    
            if (edit_fields[key].type == 'blockarray') {
                if (edit_fields[key].edit_function !== undefined) {
                    if ((result !== undefined) && (result !== null)) {
                        if (result[edit_fields[key].code] !== undefined) {
                            for (bkey in result[edit_fields[key].code]) {
                                this.app.helpers[edit_fields[key].edit_helper][edit_fields[key].edit_function]({
                                    form_id: form_id,
                                    block_field: edit_fields[key],
                                    block_key: bkey,
                                    block_code: block_code,
                                    block_suffix: block_suffix+'_'+edit_fields[key].code,
                                    field_prefix: field_prefix+block_field.code+'_',
                                    parent_block_tag_suffix: block_tag_suffix,
                                    result: result[edit_fields[key].code][bkey]
                                });
                            }    
                        }    
                    } else {
                        if (edit_fields[key].new_function !== undefined) {
                            this.app.helpers[edit_fields[key].new_helper][edit_fields[key].new_function]({
                                form_id: form_id,
                                form: form,
                                block_field: edit_fields[key],
                                block_code: block_code,
                                block_suffix: block_suffix+'_'+edit_fields[key].code,
                                field_prefix: field_prefix+block_field.code+'_',
                                parent_block_tag_suffix: block_tag_suffix
                            });
                        }
                    }    
                }
            }    
        }
    }

    saveBlockJson(params) {
        let form_id, key, block_field, control, options, data, edit_fields, block_code, block_suffix, field_prefix;
        let block_tag, block_tag_suffix, parent_block_tag_suffix, helper, res;
        form_id = params.form_id;
        block_field = params.block_field;
        block_code = params.block_code;
        block_suffix = params.block_suffix;
        field_prefix = params.field_prefix;
        parent_block_tag_suffix = params.parent_block_tag_suffix;
        edit_fields = this.app.settings.blocks[block_code+block_suffix].edit_fields;
        data = {};
        for (key in edit_fields) {
            control = form_id+'_'+field_prefix+block_field.code+parent_block_tag_suffix+'_'+edit_fields[key].code;
            if (edit_fields[key].type == 'multiselect') {
                options = [];
                $('#'+control+' option:selected').each(function() {
                    options.push($(this).val());
                });
                data[edit_fields[key].code] = options;
            } else if (edit_fields[key].type == 'block') {
                if (edit_fields[key].save_function !== undefined) {
                    data[edit_fields[key].code] = this.app.helpers[edit_fields[key].save_helper][edit_fields[key].save_function]({
                        form_id: form_id,
                        block_field: edit_fields[key],
                        block_code: block_code,
                        block_suffix: block_suffix+'_'+edit_fields[key].code,
                        field_prefix: field_prefix+block_field.code+'_',
                        parent_block_tag_suffix: parent_block_tag_suffix
                    });
                }
            } else if (edit_fields[key].type == 'blockarray') {
                if (edit_fields[key].save_function !== undefined) {
                    if (edit_fields[key].key_code !== undefined) {
                        data[edit_fields[key].code] = {};
                    } else {    
                        data[edit_fields[key].code] = [];
                    }    
                    helper = this;
                    $('#'+form_id+'_form .block-'+(field_prefix+block_field.code+'_'+edit_fields[key].code+parent_block_tag_suffix).replace(new RegExp('_', 'g'), '-')+' > .block-edit').each(function() {
                        block_tag = $(this).attr('data-tag');
                        block_tag_suffix = '_'+block_tag;
                        if (edit_fields[key].key_code !== undefined) {
                            res = helper.app.helpers[edit_fields[key].save_helper][edit_fields[key].save_function]({
                                form_id: form_id,
                                block_field: edit_fields[key],
                                block_code: block_code,
                                block_suffix: block_suffix+'_'+edit_fields[key].code,
                                field_prefix: field_prefix+block_field.code+'_',
                                parent_block_tag_suffix: block_tag_suffix
                            });
                            if (edit_fields[key].value_code !== undefined) {
                                data[edit_fields[key].code][res[edit_fields[key].key_code]] = res[edit_fields[key].value_code];
                            } else {
                                data[edit_fields[key].code][res[edit_fields[key].key_code]] = res;
                            }    
                        } else {
                            res = helper.app.helpers[edit_fields[key].save_helper][edit_fields[key].save_function]({
                                form_id: form_id,
                                block_field: edit_fields[key],
                                block_code: block_code,
                                block_suffix: block_suffix+'_'+edit_fields[key].code,
                                field_prefix: field_prefix+block_field.code+'_',
                                parent_block_tag_suffix: block_tag_suffix
                            });
                            if (edit_fields[key].value_code !== undefined) {
                                data[edit_fields[key].code].push(res[edit_fields[key].value_code]);
                            } else {
                                data[edit_fields[key].code].push(res);
                            }    
                        }    
                    });
                }
            } else if (edit_fields[key].type == 'checkbox') {
                if ($('#'+control).is(':checked')) {
                    data[edit_fields[key].code] = 1;
                } else {
                    data[edit_fields[key].code] = 0;
                }
            } else {    
                data[edit_fields[key].code] = $('#'+control).val();
            }
        }    

        return data;
    }

}    
