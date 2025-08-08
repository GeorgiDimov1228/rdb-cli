import io from "socket.io-client";
import { RdbForm } from "./rdb_form.js";
import { RdbCommonHelper } from "./rdb_common_helper.js";
import { RdbSellHelper } from "../../../rdb-sell/resources/rdbjs/rdb_sell_helper.js";
import { RdbHotelHelper } from "../../../rdb-hotel/resources/rdbjs/rdb_hotel_helper.js";
import { RdbSchoolHelper } from "../../../rdb-school/resources/rdbjs/rdb_school_helper.js";
import { RdbJobHelper } from "../../../rdb-job/resources/rdbjs/rdb_job_helper.js";
import { RdbCmsHelper } from "../../../rdb-cms/resources/rdbjs/rdb_cms_helper.js";
import { RdbCrmHelper } from "../../../rdb-crm/resources/rdbjs/rdb_crm_helper.js";
import { RdbVersionsHelper } from "../../../rdb-versions/resources/rdbjs/rdb_versions_helper.js";
import { RdbHostHelper } from "../../../rdb-host/resources/rdbjs/rdb_host_helper.js";
import { RdbErpHelper } from "../../../rdb-erp/resources/rdbjs/rdb_erp_helper.js";
import { RdbTravelHelper } from "../../../rdb-travel/resources/rdbjs/rdb_travel_helper.js";
import { RdbAutoHelper } from "../../../rdb-auto/resources/rdbjs/rdb_auto_helper.js";
import { RdbMediaHelper } from "../../../rdb-media/resources/rdbjs/rdb_media_helper.js";
import { RdbPropertyHelper } from "../../../rdb-property/resources/rdbjs/rdb_property_helper.js";
import { RdbFoodHelper } from "../../../rdb-food/resources/rdbjs/rdb_food_helper.js";

export class RdbApp {
    constructor(data) {
        let key, forms, form, app;
        this.settings = {};
        this.config = {};
        this.tables = {};
        this.forms = {};
        this.helpers = {};
        this.helpers['common'] = new RdbCommonHelper({ app: this });
        this.helpers['sell'] = new RdbSellHelper({ app: this });
        this.helpers['hotel'] = new RdbHotelHelper({ app: this });
        this.helpers['school'] = new RdbSchoolHelper({ app: this });
        this.helpers['job'] = new RdbJobHelper({ app: this });
        this.helpers['cms'] = new RdbCmsHelper({ app: this });
        this.helpers['crm'] = new RdbCrmHelper({ app: this });
        this.helpers['versions'] = new RdbVersionsHelper({ app: this });
        this.helpers['host'] = new RdbHostHelper({ app: this });
        this.helpers['erp'] = new RdbErpHelper({ app: this });
        this.helpers['travel'] = new RdbTravelHelper({ app: this });
        this.helpers['auto'] = new RdbAutoHelper({ app: this });
        this.helpers['media'] = new RdbMediaHelper({ app: this });
        this.helpers['property'] = new RdbPropertyHelper({ app: this });
        this.helpers['food'] = new RdbFoodHelper({ app: this });
        this.loadConfig().then(() => {
            if (data === undefined) {
                data = {};
            }
            if (data.api_base !== undefined) {
                this.api_base = data.api_base;
            } else {
                if (this.config.auth == 'token') {
                    this.api_base = 'https://' + this.config.api_domain + '/api';
                } else {
                    this.api_base = 'https://' + $('script[src*="/rdb.js"]')[0]['src'].replace('https://', '').split(/[/?#]/)[0] + '/sapi';
                }
            }
            this.form_tag = $('#rdb-forms').attr('data-form-tag');
            app = this;
            if (this.form_tag !== undefined) {
                $('#rdb-forms>.rdb-form').each(function () {
                    form = {};
                    form.form_id = $(this).attr('data-id');
                    form.form_type = 'master';
                    app.forms[form.form_id] = form;
                });
            }
            if (this.config.auth === 'token') {
                this.loadLang().then(() => {
                    this.loadMenu();
                });
            }
            this.loadSettings();
            this.loadTables();
            $('iframe').on('load', this.iframeLoaded);
        });
    }

    getFormTag() {
        if (this.form_tag !== undefined) {
            this.form_tag++;
        } else {
            this.form_tag = 1;
        }
        return this.form_tag;
    }

    getBlockTag() {
        if (this.block_tag !== undefined) {
            this.block_tag++;
        } else {
            this.block_tag = 1;
        }
        return this.block_tag;
    }

    showForm(data) {
        let id;
        if (data.form_id !== undefined) {
            for (id in this.forms) {
                if (id !== data.form_id) {
                    $('#'+id+'_form').hide();
                }    
            }
            $('#'+data.form_id+'_form').show();
            return;
        } else {
            for (id in this.forms) {
                $('#'+id+'_form').hide();
            }
        }
        if (data.form_type !== undefined) {
            data.app = this;
            data.form_tag = this.getFormTag();
            if (data.form_type === 'item-list') {
                data.form_id = data.form_code+'_'+data.form_tag;
            }
            if (data.form_type === 'item-edit') {
                data.form_id = this.settings.forms[data.form_code].item.code+'_'+data.item_id+'_'+data.form_tag;
            }    
            if (data.form_type === 'item-new') {
                data.item_id = 'new';
                data.form_id = this.settings.forms[data.form_code].item.code+'_'+data.item_id+'_'+data.form_tag;
            }    
            if (data.form_type === 'item-view') {
                data.form_id = this.settings.forms[data.form_code].item.code+'_view_'+data.item_id+'_'+data.form_tag;
            }    
            this.forms[data.form_id] = new RdbForm(data);
        }    
    }

    loadSettings() {
        let id;
        $.ajax({
            url: this.api_base + "/common/settings",
            type: "GET",
            data: {
            },
            headers: this.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            context: this,
            success: function(result){
                if (result.status === 'ok') {
                    for (id in result.data) {
                        this.settings[id] = result.data[id];
                    }
                    if (this.config.websocket !== 'disabled') {
                        this.socketConnect();
                    }
                    $('.rdb-link').click({app: this}, this.RdbLinkClick);
                    $('.rdb-def-link').trigger('click');
                    $('#loading-icon-container').css('display', 'none');
                } else if (result.status === 'error') {
                } else {
                }    
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    loadConfig() {
        let app = this;
        return new Promise(function (resolve, reject) {
            $.ajax({
                url: "/config",
                type: "GET",
                data: {
                },
                headers: app.getHeaders(),
                xhrFields: {
                    withCredentials: true
                },
                crossDomain: true,
                context: app,
                success: function(result){
                    if (result.status === 'ok') {
                        app.config = result.data;
                        resolve(true);
                    } else if (result.status === 'error') {
                        resolve(false);
                    } else {
                        resolve(false);
                    }
                },
                error: function(xhr){
                }
            });
        });
    }

    loadLang() {
        let app = this;
        return new Promise(function (resolve, reject) {
            $.ajax({
                url: app.api_base + "/common/menu_items/lang",
                type: "GET",
                data: {
                },
                headers: app.getHeaders(),
                xhrFields: {
                    withCredentials: true
                },
                crossDomain: true,
                context: app,
                success: function(result){
                    if (result.status === 'ok') {
                        app.config.lang = result.data;
                        resolve(true);
                    } else if (result.status === 'error') {
                        resolve(false);
                    } else {
                        resolve(false);
                    }
                },
                error: function(xhr){
                }
            });
        });
    }

    loadTables() {
        let id;
        $.ajax({
            url: this.api_base + "/common/tables",
            type: "GET",
            data: {
            },
            headers: this.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status === 'ok') {
                    for (id in result.data) {
                        this.tables[id] = result.data[id];
                    }
                } else if (result.status === 'error') {
                } else {
                }    
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }     

    RdbLinkClick(event) {
        let form, urls_base, item_title;
        if (window.innerWidth < 992) {
            $('.navbar-toggle').trigger('click');
        }
        form = {};
        form.form_code = $(this).attr('data-form-code');
        form.form_type = $(this).attr('data-form-type');
        form.item_id = $(this).attr('data-item-id');
        form.master_id = $(this).attr('data-master-id');
        if (form.form_code === 'common_rdbjs_debug') {
            console.log(event.data.app);
        } else if (form.form_type === 'item-delete') {
            urls_base = event.data.app.settings.forms[form.form_code].urls.base;
            item_title = event.data.app.settings.forms[form.form_code].item.title;
            if (confirm('Do you confirm '+item_title+' deletion?')) {
                $.ajax({
                    url: event.data.app.api_base + urls_base+'/' + form.item_id,
                    type: "DELETE",
                    data: {
                    },
                    headers: form.app.getHeaders(),
                    xhrFields: {
                        withCredentials: true
                    },
                    crossDomain: true,
                    context: this,
                    success: function(result){
                        if (result.status === 'ok') {
                            location.reload();
                        } else if (result.status === 'error') {
                            $.notify(result.error, {className: 'error', autoHide: false});
                        } else {
                            $.notify('Internal Server Error!', {className: 'error', autoHide: false});
                        }
                    },
                    error: function(xhr){
                        if (xhr.status === 401) {
                            //location.assign('https://'+location.host+'/relogin');
                        }
                    }
                });
            }
        } else {
            event.data.app.showForm(form);
        }    
    }

    socketConnect() {
        if (typeof this.socket === 'undefined') {
            this.socket = io.connect(this.settings['ws_url']);
            this.socket.app = this;
            this.socket.on('connect', function () {
                this.emit('register', {
                    rdb: {
                        radibase_ssn_key: Cookies.get('RADIBASESSNKEY'),
                        domain: window.location.hostname,
                        master_domain: this.app.settings['master_domain'],
                        memcached_host: this.app.settings['memcached_host']
                    }
                });
            });
            this.socket.on('disconnect', function (data) {
                console.log('disconnected');
            });
            this.socket.on('registered', function (data) {
                console.log('registered');
            });
            this.socket.on('unregistered', function (data) {
                console.log('unregistered');
            });
            this.socket.on('receive_app_msg', function (data) {
                console.log(data);
                if (data.message_type === 'test_msg') {
                    $.notify('Test message', 'success');
                }
            });
        } else {
            if (this.socket.disconnected) {
                this.socket.connect();
            } else {
                this.socket.emit('register', {
                    rdb: {
                        radibase_ssn_key: Cookies.get('RADIBASESSNKEY'),
                        domain: window.location.hostname,
                        master_domain: this.settings['master_domain'],
                        memcached_host: this.settings['memcached_host']
                    }
                });
            }
        }

    }

    iframeLoaded () {
        $(window).scrollTop(0);
    }

    getHeaders() {
        let headers = {};
        headers['Accept'] = 'application/json';
        if (this.config.auth == 'token') {
            headers['Authorization'] = 'Bearer ' + this.config.token;
        }
        return headers;
    }

    loadMenu() {
        let html, key, key1;
        if (this.config.auth === 'token') {
            $.ajax({
                url: this.api_base + "/common/menu_items/prepare_navigation",
                type: "GET",
                data: {
                },
                headers: this.getHeaders(),
                xhrFields: {
                    withCredentials: true
                },
                crossDomain: true,
                context: this,
                success: function(result){
                    if (result.status === 'ok') {
                        for (key in result.data) {
                            html = this.config.templates.menu_group;
                            html = html.replace(new RegExp('{group_code}', 'g'), key);
                            html = html.replace(new RegExp('{group_name}', 'g'), this.config.lang[key]);
                            $('#rdb-menu').append(html);
                            for (key1 in result.data[key]) {
                                html = this.config.templates.menu_item;
                                html = html.replace(new RegExp('{item_code}', 'g'), result.data[key][key1]['code']);
                                html = html.replace(new RegExp('{item_name}', 'g'), this.config.lang[result.data[key][key1]['code']]);
                                $('ul[data-group-code="' + key + '"]').append(html);
                            }
                        }
                    } else if (result.status === 'error') {
                    } else {
                    }
                },
                error: function(xhr){
                    if (xhr.status === 401) {
                        location.assign('https://'+location.host+'/relogin');
                    }
                }
            });
        }
    }
}