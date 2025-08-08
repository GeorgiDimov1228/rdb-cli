export class RdbHostHelper {
    constructor(data) {
        this.app = data.app;
    }

    async loadDomainProviderOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/domain_providers",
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

    async loadCloudProviderOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/cloud_providers",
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

    async loadCloudRegionOptions(control, cloud_provider_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((cloud_provider_id === undefined)||(cloud_provider_id === null)||(cloud_provider_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/cloud_regions",
            type: "GET",
            data: {
                cloud_provider_id: cloud_provider_id,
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

    async loadCloudZoneOptions(control, cloud_provider_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((cloud_provider_id === undefined)||(cloud_provider_id === null)||(cloud_provider_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/cloud_zones",
            type: "GET",
            data: {
                cloud_provider_id: cloud_provider_id,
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

    async loadDcOptions(control, cloud_region_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((cloud_region_id === undefined)||(cloud_region_id === null)||(cloud_region_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/dcs",
            type: "GET",
            data: {
                cloud_region_id: cloud_region_id,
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

    async loadItProviderOptions(control, value) {
        let key;
        await $.ajax({
            url: this.app.api_base + "/host/it_providers",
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

    async loadItProviderServiceTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/it_provider_service_types",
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

    async loadNotificationTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/notification_types",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'name'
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

    async loadNotificationChannelOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/notification_channels",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'name'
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

    async loadItProviderServiceOptions(control, it_provider_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((it_provider_id === undefined)||(it_provider_id === null)||(it_provider_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/it_provider_services",
            type: "GET",
            data: {
                it_provider_id: it_provider_id,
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

    async loadItProviderAccountOptions(control, it_provider_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((it_provider_id === undefined)||(it_provider_id === null)||(it_provider_id.length == 0)) {
            $(control).val('');
            return;
        }
        await $.ajax({
            url: this.app.api_base + "/host/it_provider_accounts",
            type: "GET",
            data: {
                it_provider_id: it_provider_id,
                limit: 0,
                raw: 1,
                order: 'name'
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

    async loadItProviderAccountParamOptions(control, it_provider_account_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((it_provider_account_id === undefined)||(it_provider_account_id === null)||(it_provider_account_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/it_provider_account_params",
            type: "GET",
            data: {
                it_provider_account_id: it_provider_account_id,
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

    async loadVmCommandParamOptions(control, vm_command_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((vm_command_id === undefined)||(vm_command_id === null)||(vm_command_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/vm_command_params",
            type: "GET",
            data: {
                vm_command_id: vm_command_id,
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

    async loadDatabaseCommandParamOptions(control, database_command_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((database_command_id === undefined)||(database_command_id === null)||(database_command_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/database_command_params",
            type: "GET",
            data: {
                database_command_id: database_command_id,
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

    async loadDatabaseStackOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/database_stacks",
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

    async loadDatabaseGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/database_groups",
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

    async loadVmGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/vm_groups",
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
                    $(control).append(new Option('--All--', ''));
                    $(control).append(new Option('--Empty--', 'null'));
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

    async loadRouteSetOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/route_sets",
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

    async loadNameserverSetOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/nameserver_sets",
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

    async loadWebStackOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/web_stacks",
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

    async loadItCompanyGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/it_company_groups",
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

    async loadWebStudioGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/web_studio_groups",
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

    async loadItCompanyOptions(control, group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((group_id === undefined)||(group_id === null)||(group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/it_companies",
            type: "GET",
            data: {
                group_id: group_id,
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

    async loadWebStudioOptions(control, group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((group_id === undefined)||(group_id === null)||(group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/web_studios",
            type: "GET",
            data: {
                group_id: group_id,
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

    async loadVmOptions(control, value) {
        let key;
        await $.ajax({
            url: this.app.api_base + "/host/vms",
            type: "GET",
            data: {
                order: 'hostname',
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
                        $(control).append(new Option(result.data[key].hostname, result.data[key].id));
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

    async loadRawVmOptions(control, value) {
        let key;
        await $.ajax({
            url: this.app.api_base + "/host/raw_vms",
            type: "GET",
            data: {
                order: 'hostname',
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
                        $(control).append(new Option(result.data[key].hostname, result.data[key].id));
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

    async loadRawDatabaseOptions(control, value) {
        let key;
        await $.ajax({
            url: this.app.api_base + "/host/raw_databases",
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

    async loadRawLbOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/raw_lbs",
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

    async loadRawLbTargetOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/raw_lb_targets",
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

    async loadRawLbTargetGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/raw_lb_target_groups",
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

    async loadSshKeyOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/ssh_keys",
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

    async loadVmSshKeyOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/vm_ssh_keys",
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
                        $(control).append(new Option(result.data[key].vm_name + ':' + result.data[key].ssh_key_name, result.data[key].id));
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

    async loadVmGroupSshKeyOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/vm_group_ssh_keys",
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
                        $(control).append(new Option(result.data[key].vm_group_name + ':' + result.data[key].ssh_key_name, result.data[key].id));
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

    async loadLxcSshKeyOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/lxc_ssh_keys",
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
                        $(control).append(new Option(result.data[key].lxc_name + ':' + result.data[key].ssh_key_name, result.data[key].id));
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

    async loadVmAppliedPackageOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/vm_applied_packages",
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
                        $(control).append(new Option(result.data[key].vm_name + ':' + result.data[key].vm_package_name, result.data[key].id));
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

    async loadVmFwGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/vm_fw_groups",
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
                        $(control).append(new Option(result.data[key].vm_name + ':' + result.data[key].fw_group_name, result.data[key].id));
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

    async loadVmDnsZoneOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/vm_dns_zones",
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
                        $(control).append(new Option(result.data[key].vm_name + ':' + result.data[key].dns_zone_name, result.data[key].id));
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

    async loadLxcDnsZoneOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/lxc_dns_zones",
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
                        $(control).append(new Option(result.data[key].lxc_name + ':' + result.data[key].dns_zone_name, result.data[key].id));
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

    async loadLxcOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/lxcs",
            type: "GET",
            data: {
                order: 'hostname',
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
                        $(control).append(new Option(result.data[key].hostname, result.data[key].id));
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

    async loadRawLxcOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/raw_lxcs",
            type: "GET",
            data: {
                order: 'hostname',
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
                        $(control).append(new Option(result.data[key].hostname, result.data[key].id));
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

    async loadPmClusterOptions(control, value) {
        let key;
        await $.ajax({
            url: this.app.api_base + "/host/pm_clusters",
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

    async loadLxdClusterOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/lxd_clusters",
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

    async loadWorkerOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/workers",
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

    async loadGpuOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/gpus",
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

    async loadRoutingRegionOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/routing_regions",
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

    async loadHealthCheckRegionOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/health_check_regions",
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

    async loadRouterOptions(control, routing_region_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((routing_region_id === undefined)||(routing_region_id === null)||(routing_region_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/routers",
            type: "GET",
            data: {
                routing_region_id: routing_region_id,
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

    async loadHealthCheckSettingOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/health_check_settings",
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

    async loadAnycastTargetHealthCheckOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/anycast_target_health_checks",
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
                        $(control).append(new Option(result.data[key].anycast_target_name, result.data[key].id));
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

    async loadLbHealthCheckOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/lb_health_checks",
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
                        $(control).append(new Option(result.data[key].lb_name+' : '+result.data[key].lb_domain_name+' : '+result.data[key].health_check_region_name, result.data[key].id));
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

    async loadAnycastTargetHealthCheckLogOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/anycast_target_health_check_log",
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
                        $(control).append(new Option(result.data[key].anycast_target_health_check_name + ':' + result.data[key].created_at, result.data[key].id));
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

    async loadLbHealthCheckLogOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/lb_health_check_log",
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
                        $(control).append(new Option(result.data[key].lb_health_check_name + ':' + result.data[key].created_at, result.data[key].id));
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

    async loadAnycastTargetHealthCheckFullLogOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/anycast_target_health_check_full_log",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'created_at',
                order_direction: 'desc'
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
                        $(control).append(new Option(result.data[key].note + ':' + result.data[key].created_at, result.data[key].id));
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

    async loadLbHealthCheckFullLogOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/lb_health_check_full_log",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'created_at',
                order_direction: 'desc'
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
                        $(control).append(new Option(result.data[key].note + ':' + result.data[key].created_at, result.data[key].id));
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

    async loadAnycastPoolOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/anycast_pools",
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

    async loadLbPoolOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/lb_pools",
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

    async loadEnvPoolOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/env_pools",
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

    async loadFwGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/fw_groups",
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

    async loadDnsRegionOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/dns_regions",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'name'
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

    async loadAppRegionOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/app_regions",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'name'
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

    async loadWorkerRegionOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/worker_regions",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'name'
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

    async loadAppTenantOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/app_tenants",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'name'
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

    async loadAppTenantGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/app_tenant_groups",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'name'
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

    async loadAppUnitOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/app_units",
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

    async loadAppSchedulerOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/app_schedulers",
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

    async loadAppUnitGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/app_unit_groups",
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

    async loadDnsRegionDefaultOptions(control, value) {
        let key, default_id;
        default_id = '';
        $.ajax({
            url: this.app.api_base + "/host/dns_regions",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'name'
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
                        if (result.data[key].default) {
                            default_id = result.data[key].id;
                        }
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        $(control).val(default_id);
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

    async loadDnsClusterOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/dns_clusters",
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

    async loadDnsZoneOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/dns_zones",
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

    async loadAnycastRouteOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/anycast_routes",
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
                        $(control).append(new Option(result.data[key].router_name + ':' + result.data[key].dst_address + ':' + result.data[key].gateway, result.data[key].id));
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

    async loadAnycastTargetGroupOptions(control, anycast_pool_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((anycast_pool_id === undefined)||(anycast_pool_id === null)||(anycast_pool_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/anycast_target_groups",
            type: "GET",
            data: {
                anycast_pool_id: anycast_pool_id,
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

    async loadLbTargetGroupOptions(control, lb_pool_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((lb_pool_id === undefined)||(lb_pool_id === null)||(lb_pool_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/lb_target_groups",
            type: "GET",
            data: {
                lb_pool_id: lb_pool_id,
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

    async loadFwRuleOptions(control, fw_group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((fw_group_id === undefined)||(fw_group_id === null)||(fw_group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/fw_groups",
            type: "GET",
            data: {
                fw_group_id: fw_group_id,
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

    async loadDnsServerOptions(control, dns_cluster_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((dns_cluster_id === undefined)||(dns_cluster_id === null)||(dns_cluster_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/dns_servers",
            type: "GET",
            data: {
                dns_cluster_id: dns_cluster_id,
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

    async loadDnsRecordOptions(control, dns_zone_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((dns_zone_id === undefined)||(dns_zone_id === null)||(dns_zone_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/dns_records",
            type: "GET",
            data: {
                dns_zone_id: dns_zone_id,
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
                        if (result.data[key].dns_region_name.length > 0) {
                            $(control).append(new Option(result.data[key].name + ':' + result.data[key].dns_region_name, result.data[key].id));
                        } else {
                            $(control).append(new Option(result.data[key].name, result.data[key].id));
                        }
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

    async loadAnycastTargetOptions(control, anycast_target_group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((anycast_target_group_id === undefined)||(anycast_target_group_id === null)||(anycast_target_group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/anycast_targets",
            type: "GET",
            data: {
                anycast_target_group_id: anycast_target_group_id,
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

    async loadLbTargetOptions(control, lb_target_group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((lb_target_group_id === undefined)||(lb_target_group_id === null)||(lb_target_group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/lb_targets",
            type: "GET",
            data: {
                lb_target_group_id: lb_target_group_id,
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

    async loadLbTargetGroupDomainOptions(control, lb_target_group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((lb_target_group_id === undefined)||(lb_target_group_id === null)||(lb_target_group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/lb_target_group_domains",
            type: "GET",
            data: {
                lb_target_group_id: lb_target_group_id,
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

    async loadLbTargetDomainOptions(control, lb_target_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((lb_target_id === undefined)||(lb_target_id === null)||(lb_target_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/lb_target_domains",
            type: "GET",
            data: {
                lb_target_id: lb_target_id,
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

    async loadLbLinkOptions(control, lb_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((lb_id === undefined)||(lb_id === null)||(lb_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/lb_links",
            type: "GET",
            data: {
                lb_id: lb_id,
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

    async loadLbOptions(control, lb_target_group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((lb_target_group_id === undefined)||(lb_target_group_id === null)||(lb_target_group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/lbs",
            type: "GET",
            data: {
                lb_target_group_id: lb_target_group_id,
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

    async loadPmNodeOptions(control, pm_cluster_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((pm_cluster_id === undefined)||(pm_cluster_id === null)||(pm_cluster_id.length == 0)) {
            $(control).val('');
            return;
        }
        await $.ajax({
            url: this.app.api_base + "/host/pm_nodes",
            type: "GET",
            data: {
                pm_cluster_id: pm_cluster_id,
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
                        $(control).append(new Option(result.data[key].hostname, result.data[key].id));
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

    async loadVpcOptions(control, value) {
        let key;
        await $.ajax({
            url: this.app.api_base + "/host/vpcs",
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

    async loadResourceLimitOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/resource_limits",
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

    async loadResourceLimitSiteOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/resource_limit_sites",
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

    async loadResourceLimitVmOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/resource_limit_vms",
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

    async loadNetOptions(control, vpc_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((vpc_id === undefined)||(vpc_id === null)||(vpc_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/nets",
            type: "GET",
            data: {
                vpc_id: vpc_id,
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
                        $(control).append(new Option(result.data[key].cidr, result.data[key].id));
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

    async loadAnycastIpOptions(control, anycast_pool_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((anycast_pool_id === undefined)||(anycast_pool_id === null)||(anycast_pool_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/anycast_ips",
            type: "GET",
            data: {
                anycast_pool_id: anycast_pool_id,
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
                        $(control).append(new Option(result.data[key].address, result.data[key].id));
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

    async loadAnycastDomainOptions(control, anycast_pool_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((anycast_pool_id === undefined)||(anycast_pool_id === null)||(anycast_pool_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/anycast_domains",
            type: "GET",
            data: {
                anycast_pool_id: anycast_pool_id,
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
                        $(control).append(new Option(result.data[key].domain, result.data[key].id));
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

    async loadLbDomainOptions(control, lb_pool_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((lb_pool_id === undefined)||(lb_pool_id === null)||(lb_pool_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/lb_domains",
            type: "GET",
            data: {
                lb_pool_id: lb_pool_id,
                limit: 0,
                raw: 1,
                order: 'domain'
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
                        $(control).append(new Option(result.data[key].domain, result.data[key].id));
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

    async loadWebsiteOptions(control, web_stack_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((web_stack_id === undefined)||(web_stack_id === null)||(web_stack_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/websites",
            type: "GET",
            data: {
                web_stack_id: web_stack_id,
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

    async loadEnvOptions(control, env_pool_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((env_pool_id === undefined)||(env_pool_id === null)||(env_pool_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/envs",
            type: "GET",
            data: {
                env_pool_id: env_pool_id,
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

    async loadAnycastNetOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/nets",
            type: "GET",
            data: {
                is_anycast: true,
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
                        $(control).append(new Option(result.data[key].cidr, result.data[key].id));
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

    async loadTransportNetOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/nets",
            type: "GET",
            data: {
                is_transport: true,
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
                        $(control).append(new Option(result.data[key].cidr, result.data[key].id));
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

    async loadTransportIpOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/transport_ips",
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
                        $(control).append(new Option(result.data[key].address, result.data[key].id));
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

    async loadVmParamOptions(control, vm_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((vm_id === undefined)||(vm_id === null)||(vm_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/vm_params",
            type: "GET",
            data: {
                vm_id: vm_id,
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

    async loadDatabaseParamOptions(control, database_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((database_id === undefined)||(database_id === null)||(database_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/database_params",
            type: "GET",
            data: {
                database_id: database_id,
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

    async loadAppParamOptions(control, app_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((app_id === undefined)||(app_id === null)||(app_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/app_params",
            type: "GET",
            data: {
                app_id: app_id,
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

    async loadDatabaseVarOptions(control, database_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((database_id === undefined)||(database_id === null)||(database_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/database_vars",
            type: "GET",
            data: {
                database_id: database_id,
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

    async loadDatabaseGroupVarOptions(control, database_group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((database_group_id === undefined)||(database_group_id === null)||(database_group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/database_group_vars",
            type: "GET",
            data: {
                database_group_id: database_group_id,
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

    async loadDatabaseSchemaOptions(control, database_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((database_id === undefined)||(database_id === null)||(database_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/database_schemas",
            type: "GET",
            data: {
                database_id: database_id,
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

    async loadDatabaseUserOptions(control, database_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((database_id === undefined)||(database_id === null)||(database_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/database_users",
            type: "GET",
            data: {
                database_id: database_id,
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

    async loadDatabasePermissionOptions(control, database_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((database_id === undefined)||(database_id === null)||(database_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/database_permissions",
            type: "GET",
            data: {
                database_id: database_id,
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
                        $(control).append(new Option(result.data[key].database_permission_name, result.data[key].id));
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

    async loadLbParamOptions(control, lb_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((lb_id === undefined)||(lb_id === null)||(lb_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/lb_params",
            type: "GET",
            data: {
                lb_id: lb_id,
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

    async loadLbTargetParamOptions(control, lb_target_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((lb_target_id === undefined)||(lb_target_id === null)||(lb_target_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/lb_target_params",
            type: "GET",
            data: {
                lb_target_id: lb_target_id,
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

    async loadKubeClusterParamOptions(control, kube_cluster_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((kube_cluster_id === undefined)||(kube_cluster_id === null)||(kube_cluster_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/kube_cluster_params",
            type: "GET",
            data: {
                kube_cluster_id: kube_cluster_id,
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

    async loadCephPoolParamOptions(control, ceph_pool_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((ceph_pool_id === undefined)||(ceph_pool_id === null)||(ceph_pool_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/ceph_pool_params",
            type: "GET",
            data: {
                ceph_pool_id: ceph_pool_id,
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

    async loadNfsStorageParamOptions(control, nfs_storage_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((nfs_storage_id === undefined)||(nfs_storage_id === null)||(nfs_storage_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/nfs_storage_params",
            type: "GET",
            data: {
                nfs_storage_id: nfs_storage_id,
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

    async loadKubeNodeParamOptions(control, kube_node_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((kube_node_id === undefined)||(kube_node_id === null)||(kube_node_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/kube_node_params",
            type: "GET",
            data: {
                kube_node_id: kube_node_id,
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

    async loadVmCommandOptions(control, vm_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((vm_id === undefined)||(vm_id === null)||(vm_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/vm_commands",
            type: "GET",
            data: {
                vm_id: vm_id,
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

    async loadDatabaseCommandOptions(control, database_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((database_id === undefined)||(database_id === null)||(database_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/database_commands",
            type: "GET",
            data: {
                database_id: database_id,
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

    async loadDatabaseOptions(control, database_stack_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((database_stack_id === undefined)||(database_stack_id === null)||(database_stack_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/databases",
            type: "GET",
            data: {
                order: 'name',
                database_stack_id: database_stack_id,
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

    async loadKubeNodeOptions(control, kube_cluster_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((kube_cluster_id === undefined)||(kube_cluster_id === null)||(kube_cluster_id.length == 0)) {
            $(control).val('');
            return;
        }
        await $.ajax({
            url: this.app.api_base + "/host/kube_nodes",
            type: "GET",
            data: {
                order: 'name',
                kube_cluster_id: kube_cluster_id,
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

    async loadDbVersionOptions(control, db_type_id, value) {
        let key, default_id;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((db_type_id === undefined)||(db_type_id === null)||(db_type_id.length == 0)) {
            $(control).val('');
            return;
        }
        default_id = '';
        $.ajax({
            url: this.app.api_base + "/host/db_versions",
            type: "GET",
            data: {
                order: 'number',
                order_direction: 'desc',
                db_type_id: db_type_id,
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
                        if (result.data[key].default) {
                            default_id = result.data[key].id;
                        }
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        if (value === undefined) {
                            $(control).val(default_id);
                        }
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

    async loadKubeVersionOptions(control, kube_distro_id, value) {
        let key, default_id;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((kube_distro_id === undefined)||(kube_distro_id === null)||(kube_distro_id.length == 0)) {
            $(control).val('');
            return;
        }
        default_id = '';
        $.ajax({
            url: this.app.api_base + "/host/kube_versions",
            type: "GET",
            data: {
                order: 'number',
                order_direction: 'desc',
                kube_distro_id: kube_distro_id,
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
                        if (result.data[key].default) {
                            default_id = result.data[key].id;
                        }
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        if (value === undefined) {
                            $(control).val(default_id);
                        }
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

    async loadVmPackageVersionOptions(control, vm_package_id, value) {
        let key, default_id;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((vm_package_id === undefined)||(vm_package_id === null)||(vm_package_id.length == 0)) {
            $(control).val('');
            return;
        }
        default_id = '';
        $.ajax({
            url: this.app.api_base + "/host/vm_package_versions",
            type: "GET",
            data: {
                order: 'number',
                order_direction: 'desc',
                vm_package_id: vm_package_id,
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
                        if (result.data[key].default) {
                            default_id = result.data[key].id;
                        }
                    }
                    if (value > 0) {
                        $(control).val(value);
                    } else {
                        if (value === undefined) {
                            $(control).val(default_id);
                        }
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
    async loadRouteOptions(control, route_set_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((route_set_id === undefined)||(route_set_id === null)||(route_set_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/routes",
            type: "GET",
            data: {
                order: 'name',
                route_set_id: route_set_id,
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
                        $(control).append(new Option(result.data[key].destination, result.data[key].id));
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
    async loadNameserverOptions(control, nameserver_set_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((nameserver_set_id === undefined)||(nameserver_set_id === null)||(nameserver_set_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/nameservers",
            type: "GET",
            data: {
                order: 'name',
                nameserver_set_id: nameserver_set_id,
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
                        $(control).append(new Option(result.data[key].address, result.data[key].id));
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
    async loadIntTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/int_types",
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

    async loadDbTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/db_types",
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

    async loadKubeDistroOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/kube_distros",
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

    async loadKubeClusterOptions(control, value) {
        let key;
        await $.ajax({
            url: this.app.api_base + "/host/kube_clusters",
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

    async loadCephPoolOptions(control, value) {
        let key;
        await $.ajax({
            url: this.app.api_base + "/host/ceph_pools",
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

    async loadNfsStorageOptions(control, value) {
        let key;
        await $.ajax({
            url: this.app.api_base + "/host/nfs_storages",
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

    async loadVmManagedTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/vm_managed_types",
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

    async loadAppTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/app_types",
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

    async loadAppTemplateOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/app_templates",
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

    async loadAppOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/apps",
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

    async loadKvDbTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/kv_db_types",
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

    async loadPostInstallationOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/post_installations",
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

    async loadLbTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/lb_types",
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

    async loadLbTargetTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/lb_target_types",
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

    async loadWebServerTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/web_server_types",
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

    async loadKubeNodeTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/kube_node_types",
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

    async loadKubeStorageTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/kube_storage_types",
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

    async loadWorkerTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/worker_types",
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

    async loadDiskTypeOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/disk_types",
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

    async loadLogFileOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/log_files",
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

    async loadLogFileRecordOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/log_file_records",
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
                        $(control).append(new Option(result.data[key].log_file_name + ':' + result.data[key].created_at, result.data[key].id));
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

    async loadNetProtocolHealthOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/net_protocols",
            type: "GET",
            data: {
                limit: 0,
                for_health: true,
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

    async loadNetProtocolFirewallOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/net_protocols",
            type: "GET",
            data: {
                limit: 0,
                for_firewall: true,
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

    async loadNetProtocolLbOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/net_protocols",
            type: "GET",
            data: {
                limit: 0,
                for_lb: true,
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

    async loadCloudResourceOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/cloud_resources",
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

    async loadVmImageOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/vm_images",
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

    async loadVmImageVersionOptions(control, vm_image_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((vm_image_id === undefined)||(vm_image_id === null)||(vm_image_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/vm_image_versions",
            type: "GET",
            data: {
                vm_image_id: vm_image_id,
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

    async loadVmPackageOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/host/vm_packages",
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

    async loadVmIntOptions(control, vm_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((vm_id === undefined)||(vm_id === null)||(vm_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/vm_ints",
            type: "GET",
            data: {
                vm_id: vm_id,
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

    async loadLxcIntOptions(control, lxc_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((lxc_id === undefined)||(lxc_id === null)||(lxc_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/lxc_ints",
            type: "GET",
            data: {
                lxc_id: lxc_id,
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

    async loadPmNodeIntOptions(control, pm_node_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((pm_node_id === undefined)||(pm_node_id === null)||(pm_node_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/pm_node_ints",
            type: "GET",
            data: {
                pm_node_id: pm_node_id,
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

    async loadPmNodeDiskOptions(control, pm_node_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((pm_node_id === undefined)||(pm_node_id === null)||(pm_node_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/host/pm_node_disks",
            type: "GET",
            data: {
                pm_node_id: pm_node_id,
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

}