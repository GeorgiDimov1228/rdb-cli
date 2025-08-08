export class RdbSellHelper {
    constructor(data) {
        this.app = data.app;
    }

    async loadPriceListOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/sell/price_lists",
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

    async loadProductGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/sell/product_groups",
            type: "GET",
            data: {
                limit: 0,
                raw: 1,
                order: 'number'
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

    async loadProductGroupTagsOptions(control, tags, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((tags === undefined)||(tags === null)||(tags.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/sell/product_groups",
            type: "GET",
            data: {
                tags: tags,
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

    async loadProductCategoryGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/sell/product_category_groups",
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

    async loadIndustryCategoryGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/sell/industry_category_groups",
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

    async loadCompanyGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/sell/company_groups",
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

    async loadCompanyOptions(control, group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((group_id === undefined)||(group_id === null)||(group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/sell/companies",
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

    async loadPartnerGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/sell/partner_groups",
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

    async loadPartnerOptions(control, group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((group_id === undefined)||(group_id === null)||(group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/sell/partners",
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

    async loadStoreGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/sell/store_groups",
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

    async loadStoreOptions(control, group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((group_id === undefined)||(group_id === null)||(group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/sell/stores",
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

    async loadInvoiceCompanyGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/sell/invoice_company_groups",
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

    async loadInvoiceCompanyOptions(control, group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((group_id === undefined)||(group_id === null)||(group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/sell/invoice_companies",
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

    async loadOwnInvoiceCompanyGroupOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/sell/own_invoice_company_groups",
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

    async loadOwnInvoiceCompanyOptions(control, group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((group_id === undefined)||(group_id === null)||(group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/sell/own_invoice_companies",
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

    async loadProductOptions(control, group_id, value) {
        let key;
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        if ((group_id === undefined)||(group_id === null)||(group_id.length == 0)) {
            $(control).val('');
            return;
        }
        $.ajax({
            url: this.app.api_base + "/sell/products",
            type: "GET",
            data: {
                group_id: group_id,
                limit: 0,
                raw: 1,
                order: 'number'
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

    async loadSubscriptionOptions(control, value) {
        let key;
        $.ajax({
            url: this.app.api_base + "/sell/subscriptions",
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
                        $(control).append(new Option(result.data[key].description, result.data[key].id));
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

    loadBillingPeriodOptions(control, value) {
        $(control+' option').remove();
        $(control).append(new Option('', ''));
        $(control).append(new Option('one time', '0'));
        $(control).append(new Option('1 month', '1'));
        $(control).append(new Option('3 months', '3'));
        $(control).append(new Option('6 months', '6'));
        $(control).append(new Option('12 months', '12'));

        if (value >= 0) {
            $(control).val(value);    
        } else {
            $(control).val('');    
        }    
    }

}    