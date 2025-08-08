export class RdbForm {
    constructor(data) {
        let form, html, sel_form, sel_form_item_edit, sel_form_item_view;
        this.app = data.app;
        form = this.app.settings.forms[data.form_code];
        this.form = form.form;
        this.item = form.item;
        this.templates = form.templates;
        this.urls = form.urls;
        this.filter_fields = form.filter_fields;
        this.list_fields = form.list_fields;
        this.edit_fields = form.edit_fields;
        this.view_fields = form.view_fields;
        this.quick_fields = form.quick_fields;
        this.actions = form.actions;
        this.form_page = form.form_page;
        this.form_limit = form.form_limit;
        this.order = form.order;
        this.order_direction = form.order_direction;
        this.order2 = form.order2;
        this.order_direction2 = form.order_direction2;
        this.order3 = form.order3;
        this.order_direction3 = form.order_direction3;
        this.form_code = data.form_code;
        this.form_type = data.form_type;
        this.form_tag = data.form_tag;
        this.form_id = data.form_id;
        this.item_id = data.item_id;
        this.master_id = data.master_id;
        this.parent_id = data.parent_id;
        this.parent_items_field_code = data.parent_items_field_code;
        this.filter_field_values = data.filter_field_values || {};

        html = this.app.settings.templates.common_layouts_form;
        html = html.replace('{form_id}', this.form_id+'_form');
        $('#rdb-forms').append(html);
        sel_form = $('#'+this.form_id+'_form');
        sel_form_item_edit = $('#'+this.form_id+'_form .item-edit');
        sel_form_item_view = $('#'+this.form_id+'_form .item-view');
        if (this.form_type === 'item-list') {
            html = this.app.settings.templates[this.app.settings.forms[this.form_code].templates.form];
            html = html.replace(new RegExp('#tag#', 'g'), this.form_tag);
            sel_form.html(html);
            sel_form.attr('data-id', this.form_id);
            this.renderItemList();
        } else if (this.form_type === 'item-edit') {
            if (this.app.settings.forms[this.form_code].templates.item_update !== undefined) {
                html = this.app.settings.templates[this.app.settings.forms[this.form_code].templates.item_update];
            } else {
                html = this.app.settings.templates[this.app.settings.forms[this.form_code].templates.item_edit];
            }
            html = html.replace(new RegExp('#id#', 'g'), this.item_id);
            html = html.replace(new RegExp('#tag#', 'g'), this.form_tag);
            sel_form.html(html);
            sel_form.attr('data-id', this.form_id);
            sel_form_item_edit.attr('data-id', this.item_id);
            sel_form_item_edit.attr('data-tag', this.form_tag);
            this.renderItemEdit();
        } else if (this.form_type === 'item-new') {
            html = this.app.settings.templates[this.app.settings.forms[this.form_code].templates.item_edit];
            html = html.replace(new RegExp('#id#', 'g'), this.item_id);
            html = html.replace(new RegExp('#tag#', 'g'), this.form_tag);
            sel_form.html(html);
            sel_form.attr('data-id', this.form_id);
            sel_form_item_edit.attr('data-id', this.item_id);
            sel_form_item_edit.attr('data-tag', this.form_tag);
            $('#'+this.form_id+'_form .edit-form-only').remove();
            this.renderItemNew();
        } else if (this.form_type === 'item-view') {
            html = this.app.settings.templates[this.app.settings.forms[this.form_code].templates.item_view];
            html = html.replace(new RegExp('#id#', 'g'), this.item_id);
            html = html.replace(new RegExp('#tag#', 'g'), this.form_tag);
            sel_form.html(html);
            sel_form.attr('data-id', this.form_id);
            sel_form_item_view.attr('data-id', this.item_id);
            sel_form_item_view.attr('data-tag', this.form_tag);
            this.renderItemView();
        }    
        sel_form.show();
    }

    async renderItemList() {
        let key, control, dependent_control, dependent_control2, dependent_control3, dependent_control_2, dependent_control2_2, dependent_control_3, dependent_control2_3, data;
        if (this.filter_fields !== undefined) {
            for (key in this.filter_fields) {
                if (this.filter_fields[key].type === 'select') {
                    control = 'f_'+this.item.code+'_'+this.filter_fields[key].code+'_'+this.form_tag;
                    if (this.filter_fields[key].init_function !== undefined) {
                        if (this.filter_fields[key].master_value !== undefined) {
                            await this.app.helpers[this.filter_fields[key].init_helper][this.filter_fields[key].init_function]('#'+control, this.filter_fields[key].master_value, this.filter_field_values[this.filter_fields[key].code] || '');
                        } else {
                            await this.app.helpers[this.filter_fields[key].init_helper][this.filter_fields[key].init_function]('#'+control, this.filter_field_values[this.filter_fields[key].code] || '');
                        }    
                    } else {
                        $('#'+control).val(this.filter_field_values[this.filter_fields[key].code] || '');
                    }
                    if (this.filter_fields[key].dependent_code !== undefined) {
                        dependent_control = 'f_'+this.item.code+'_'+this.filter_fields[key].dependent_code+'_'+this.form_tag;
                        data = {
                            dependent_function: this.filter_fields[key].dependent_function,
                            dependent_helper: this.filter_fields[key].dependent_helper,
                            dependent_control: dependent_control,
                            app: this.app
                        }
                        if (this.filter_fields[key].dependent_code2 !== undefined) {
                            dependent_control2 = 'f_'+this.item.code+'_'+this.filter_fields[key].dependent_code2+'_'+this.form_tag;
                            data.dependent_function2 = this.filter_fields[key].dependent_function2;
                            data.dependent_helper2 = this.filter_fields[key].dependent_helper;
                            data.dependent_control2 = dependent_control2;
                        }
                        $('#'+control).change(data, function(event) {
                            event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val());
                            if (event.data.dependent_control2 !== undefined) {
                                event.data.app.helpers[event.data.dependent_helper2][event.data.dependent_function2]('#'+event.data.dependent_control2, '');
                            }
                        });
                        await this.app.helpers[this.filter_fields[key].dependent_helper][this.filter_fields[key].dependent_function]('#'+dependent_control, this.filter_field_values[this.filter_fields[key].code] || '', this.filter_field_values[this.filter_fields[key].dependent_code] || '');
                    }
                    if (this.filter_fields[key].dependent_code_2 !== undefined) {
                        dependent_control_2 = 'f_'+this.item.code+'_'+this.filter_fields[key].dependent_code_2+'_'+this.form_tag;
                        $('#'+control).change({
                            dependent_function: this.filter_fields[key].dependent_function_2,
                            dependent_helper: this.filter_fields[key].dependent_helper_2,
                            dependent_control: dependent_control_2,
                            app: this.app
                        }, function(event) {
                            event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val());
                        });
                        await this.app.helpers[this.filter_fields[key].dependent_helper_2][this.filter_fields[key].dependent_function_2]('#'+dependent_control_2, this.filter_field_values[this.filter_fields[key].code] || '', this.filter_field_values[this.filter_fields[key].dependent_code_2] || '');
                    }
                    if (this.filter_fields[key].dependent_code_3 !== undefined) {
                        dependent_control_3 = 'f_'+this.item.code+'_'+this.filter_fields[key].dependent_code_3+'_'+this.form_tag;
                        $('#'+control).change({
                            dependent_function: this.filter_fields[key].dependent_function_3,
                            dependent_helper: this.filter_fields[key].dependent_helper_3,
                            dependent_control: dependent_control_3,
                            app: this.app
                        }, function(event) {
                            event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val());
                        });
                        await this.app.helpers[this.filter_fields[key].dependent_helper_3][this.filter_fields[key].dependent_function_3]('#'+dependent_control_3, this.filter_field_values[this.filter_fields[key].code] || '', this.filter_field_values[this.filter_fields[key].dependent_code_3] || '');
                    }
                    if (this.filter_fields[key].dependent_code2 !== undefined) {
                        dependent_control2 = 'f_'+this.item.code+'_'+this.filter_fields[key].dependent_code2+'_'+this.form_tag;
                        $('#'+dependent_control).change({
                            dependent_function: this.filter_fields[key].dependent_function2,
                            dependent_helper: this.filter_fields[key].dependent_helper2,
                            dependent_control: dependent_control2,
                            app: this.app
                        }, function(event) {
                            event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val());
                        });
                        await this.app.helpers[this.filter_fields[key].dependent_helper2][this.filter_fields[key].dependent_function2]('#'+dependent_control2, this.filter_field_values[this.filter_fields[key].dependent_code] || '', this.filter_field_values[this.filter_fields[key].dependent_code2] || '');
                    }
                    if (this.filter_fields[key].dependent_code2_2 !== undefined) {
                        dependent_control2_2 = 'f_'+this.item.code+'_'+this.filter_fields[key].dependent_code2_2+'_'+this.form_tag;
                        $('#'+dependent_control).change({
                            dependent_function: this.filter_fields[key].dependent_function2_2,
                            dependent_helper: this.filter_fields[key].dependent_helper2_2,
                            dependent_control: dependent_control2_2,
                            app: this.app
                        }, function(event) {
                            event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val());
                        });
                        await this.app.helpers[this.filter_fields[key].dependent_helper2_2][this.filter_fields[key].dependent_function2_2]('#'+dependent_control2_2, this.filter_field_values[this.filter_fields[key].dependent_code] || '', this.filter_field_values[this.filter_fields[key].dependent_code2_2] || '');
                    }
                    if (this.filter_fields[key].dependent_code2_3!== undefined) {
                        dependent_control2_3 = 'f_'+this.item.code+'_'+this.filter_fields[key].dependent_code2_3+'_'+this.form_tag;
                        $('#'+dependent_control).change({
                            dependent_function: this.filter_fields[key].dependent_function2_3,
                            dependent_helper: this.filter_fields[key].dependent_helper2_3,
                            dependent_control: dependent_control2_3,
                            app: this.app
                        }, function(event) {
                            event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val());
                        });
                        await this.app.helpers[this.filter_fields[key].dependent_helper2_3][this.filter_fields[key].dependent_function2_3]('#'+dependent_control2_3, this.filter_field_values[this.filter_fields[key].dependent_code] || '', this.filter_field_values[this.filter_fields[key].dependent_code2_3] || '');
                    }
                    if (this.filter_fields[key].dependent_code3 !== undefined) {
                        dependent_control3 = 'f_'+this.item.code+'_'+this.filter_fields[key].dependent_code3+'_'+this.form_tag;
                        $('#'+dependent_control2).change({
                            dependent_function: this.filter_fields[key].dependent_function3,
                            dependent_helper: this.filter_fields[key].dependent_helper3,
                            dependent_control: dependent_control3,
                            app: this.app
                        }, function(event) {
                            event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val());
                        });
                        await this.app.helpers[this.filter_fields[key].dependent_helper3][this.filter_fields[key].dependent_function3]('#'+dependent_control3, this.filter_field_values[this.filter_fields[key].dependent_code2] || '', this.filter_field_values[this.filter_fields[key].dependent_code3] || '');
                    }    
                } else if ((this.filter_fields[key].type === 'text') || (this.filter_fields[key].type === 'readonly')) {
                    control = 'f_'+this.item.code+'_'+this.filter_fields[key].code+'_'+this.form_tag;
                    $('#'+control).val(this.filter_field_values[this.filter_fields[key].code] || '');
                }
            }
            $('#'+this.form_id+'_form .rdb-button[data="form-search"]').click({form: this}, this.rdbButtonClick);
            $('#'+this.form_id+'_form .rdb-button[data="form-close"]').click({form: this}, this.rdbButtonClick);
            this.searchForm();
        } else {
            this.listForm();
        }
        $('#'+this.form_id+'_form .rdb-button[data="form-page-prev"]').click({form: this}, this.rdbButtonClick);
        $('#'+this.form_id+'_form .rdb-button[data="form-page-next"]').click({form: this}, this.rdbButtonClick);
        $('#'+this.form_id+'_form .rdb-button[data="item-add"]').click({form: this}, this.rdbButtonClick);
        $('#'+this.form_id+'_form .rdb-button[data="item-add-quick"]').click({form: this}, this.rdbButtonClick);
    }

    searchForm() {
        let key, control;
        for (key in this.filter_fields) {
            control = 'f_'+this.item.code+'_'+this.filter_fields[key].code+'_'+this.form_tag;
            if ((this.filter_fields[key].type === 'select')||(this.filter_fields[key].type === 'dependentselect')||(this.filter_fields[key].type === 'text')||(this.filter_fields[key].type === 'textarea')||(this.filter_fields[key].type === 'readonly')) {
                this.filter_fields[key].value = $('#'+control).val();
            }
            if (this.filter_fields[key].type === 'checkbox') {
                this.filter_fields[key].value = $('#'+control).is(':checked');
            }
        }
        this.form_page = 1;
        this.listForm();
    }

    listForm() {
        let key, keys, k, lkey, html, html_mob, data, map_class, rdbButtonClick, sel_items, sel_items_mob, form;
        rdbButtonClick = this.rdbButtonClick;
        data = {
            page: this.form_page,
            limit: this.form_limit,
            order: this.order,
            order_direction: this.order_direction,
            order2: this.order2,
            order_direction2: this.order_direction2,
            order3: this.order3,
            order_direction3: this.order_direction3
        }
        for (key in this.filter_fields) {
            data[this.filter_fields[key].code] = this.filter_fields[key].value;
        }
        $.ajax({
            url: this.app.api_base + this.urls.base,
            type: "GET",
            data: data,
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            context: this,
            success: function(result){
                if (result.status === 'ok') {
                    this.app.tables[this.form.code] = result.data;
                    sel_items = $('#'+this.form_id+'_items');
                    sel_items.html('');
                    sel_items_mob = $('#'+this.form_id+'_items_mob');
                    sel_items_mob.html('');
                    keys = Object.keys(result.data);
                    form = this;
                    keys.sort(function (a, b) {
                        if (result.data[a][form.order] !== undefined) {
                            if (result.data[a][form.order] > result.data[b][form.order]) {
                                if (form.order_direction == 'desc') {
                                    return -1;
                                } else {
                                    return 1;
                                }
                            }
                            if (result.data[a][form.order] < result.data[b][form.order]) {
                                if (form.order_direction == 'desc') {
                                    return 1;
                                } else {
                                    return -1;
                                }
                            }
                            //return 0;
                        } else {
                            if (a > b) {
                                if (form.order_direction == 'desc') {
                                    return -1;
                                } else {
                                    return 1;
                                }
                            }
                            if (a < b) {
                                if (form.order_direction == 'desc') {
                                    return 1;
                                } else {
                                    return -1;
                                }
                            }
                            //return 0;
                        }
                        if (result.data[a][form.order2] !== undefined) {
                            if (result.data[a][form.order2] > result.data[b][form.order2]) {
                                if (form.order_direction2 == 'desc') {
                                    return -1;
                                } else {
                                    return 1;
                                }
                            }
                            if (result.data[a][form.order2] < result.data[b][form.order2]) {
                                if (form.order_direction2 == 'desc') {
                                    return 1;
                                } else {
                                    return -1;
                                }
                            }
                            //return 0;
                        } else {
                            if (a > b) {
                                if (form.order_direction2 == 'desc') {
                                    return -1;
                                } else {
                                    return 1;
                                }
                            }
                            if (a < b) {
                                if (form.order_direction2 == 'desc') {
                                    return 1;
                                } else {
                                    return -1;
                                }
                            }
                            //return 0;
                        }
                        if (result.data[a][form.order3] !== undefined) {
                            if (result.data[a][form.order3] > result.data[b][form.order3]) {
                                if (form.order_direction3 == 'desc') {
                                    return -1;
                                } else {
                                    return 1;
                                }
                            }
                            if (result.data[a][form.order3] < result.data[b][form.order3]) {
                                if (form.order_direction3 == 'desc') {
                                    return 1;
                                } else {
                                    return -1;
                                }
                            }
                            //return 0;
                        } else {
                            if (a > b) {
                                if (form.order_direction3 == 'desc') {
                                    return -1;
                                } else {
                                    return 1;
                                }
                            }
                            if (a < b) {
                                if (form.order_direction3 == 'desc') {
                                    return 1;
                                } else {
                                    return -1;
                                }
                            }
                            //return 0;
                        }
                        return 0;
                    });
                    for (k in keys) {
                        key = keys[k];
                        html = this.app.settings.templates[this.templates.item];
                        html = html.replace(new RegExp('#id#', 'g'), result.data[key].id);
                        sel_items.append(html);
                        html_mob = this.app.settings.templates[this.templates.item + '_mob'];
                        html_mob = html_mob.replace(new RegExp('#id#', 'g'), result.data[key].id);
                        sel_items_mob.append(html_mob);
                        for (lkey in this.list_fields) {
                            if ((this.list_fields[lkey].type === 'text')||(this.list_fields[lkey].type === 'textarea')||(this.list_fields[lkey].type === 'readonly')) {
                                if (this.list_fields[lkey].map !== undefined) {
                                    if (this.list_fields[lkey].map[this.app.tables[this.form.code][result.data[key].id][this.list_fields[lkey].code]] !== undefined) {
                                        $('#'+this.form_id+'_items tr[data-id='+result.data[key].id+'] [data="'+this.list_fields[lkey].code+'"]').html(this.list_fields[lkey].map[this.app.tables[this.form.code][result.data[key].id][this.list_fields[lkey].code]].value);
                                        $('#'+this.form_id+'_items_mob tr[data-id='+result.data[key].id+'] [data="'+this.list_fields[lkey].code+'"]').html(this.list_fields[lkey].map[this.app.tables[this.form.code][result.data[key].id][this.list_fields[lkey].code]].value);
                                    } else {
                                        $('#'+this.form_id+'_items tr[data-id='+result.data[key].id+'] [data="'+this.list_fields[lkey].code+'"]').html(this.list_fields[lkey].nomatch);
                                        $('#'+this.form_id+'_items_mob tr[data-id='+result.data[key].id+'] [data="'+this.list_fields[lkey].code+'"]').html(this.list_fields[lkey].nomatch);
                                    }
                                } else {
                                    $('#'+this.form_id+'_items tr[data-id="'+result.data[key].id+'"] [data="'+this.list_fields[lkey].code+'"]').html(result.data[key][this.list_fields[lkey].code]);
                                    $('#'+this.form_id+'_items_mob tr[data-id="'+result.data[key].id+'"] [data="'+this.list_fields[lkey].code+'"]').html(result.data[key][this.list_fields[lkey].code]);
                                }
                            }    
                            if (this.list_fields[lkey].type === 'glyphicon') {
                                if (this.list_fields[lkey].map[result.data[key][this.list_fields[lkey].code]] !== undefined) {
                                    map_class = '';
                                    if (this.list_fields[lkey].map[result.data[key][this.list_fields[lkey].code]].class !== undefined ) {
                                        map_class = ' '+this.list_fields[lkey].map[result.data[key][this.list_fields[lkey].code]].class;
                                    }
                                    $('#'+this.form_id+'_items tr[data-id="'+result.data[key].id+'"] [data="'+this.list_fields[lkey].code+'"]').html('<span class="glyphicon glyphicon-'+this.list_fields[lkey].map[result.data[key][this.list_fields[lkey].code]].glyphicon+map_class+'" title="' + (this.list_fields[lkey].map[result.data[key][this.list_fields[lkey].code]]['title_'+this.app.settings.app_locale] || this.list_fields[lkey].map[result.data[key][this.list_fields[lkey].code]].title) + '"></span>');
                                    $('#'+this.form_id+'_items_mob tr[data-id="'+result.data[key].id+'"] [data="'+this.list_fields[lkey].code+'"]').html('<span class="glyphicon glyphicon-'+this.list_fields[lkey].map[result.data[key][this.list_fields[lkey].code]].glyphicon+map_class+'" title="' + (this.list_fields[lkey].map[result.data[key][this.list_fields[lkey].code]]['title_'+this.app.settings.app_locale] || this.list_fields[lkey].map[result.data[key][this.list_fields[lkey].code]].title) + '"></span>');
                                }
                            }
                            if (this.list_fields[lkey].type === 'poll') {
                                let poll_id = result.data[key].id;
                                let poll_code = this.list_fields[lkey].code;
                                $('#'+this.form_id+'_items tr[data-id="'+poll_id+'"] [data="'+poll_code+'"]').html('<span class="glyphicon glyphicon-repeat glyphicon-spin"></span>');
                                $('#'+this.form_id+'_items_mob tr[data-id="'+poll_id+'"] [data="'+poll_code+'"]').html('<span class="glyphicon glyphicon-repeat glyphicon-spin"></span>');
                                $.ajax({
                                    url: this.app.api_base + this.urls.base + '/' + result.data[key].id + '/poll',
                                    type: "GET",
                                    headers: {Accept: 'application/json'},
                                    xhrFields: {
                                        withCredentials: true
                                    },
                                    crossDomain: true,
                                    context: this,
                                    success: function (result) {
                                        if (result.status === 'ok') {
                                            $('#'+this.form_id+'_items tr[data-id="'+poll_id+'"] [data="'+poll_code+'"]').html(result.data[poll_code]);
                                            $('#'+this.form_id+'_items_mob tr[data-id="'+poll_id+'"] [data="'+poll_code+'"]').html(result.data[poll_code]);
                                        } else if (result.status === 'error') {
                                            this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                                        } else {
                                            this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                                        }
                                    },
                                    error: function (xhr) {
                                        if (xhr.status === 401) {
                                            location.assign('https://' + location.host + '/relogin');
                                        }
                                    }
                                });
                            }
                        }
                        if (this.view_fields !== undefined) {
                            $('#'+this.form_id+'_items tr[data-id="'+result.data[key].id+'"] [data="item-view"]').click({form: this}, rdbButtonClick).show();
                            $('#'+this.form_id+'_items_mob tr[data-id="'+result.data[key].id+'"] [data="item-view"]').click({form: this}, rdbButtonClick).show();
                        }

                        $('#'+this.form_id+'_items tr[data-id="'+result.data[key].id+'"] [data="item-save-quick"]').click({form: this}, rdbButtonClick);
                        $('#'+this.form_id+'_items_mob tr[data-id="'+result.data[key].id+'"] [data="item-save-quick"]').click({form: this}, rdbButtonClick);
                        $('#'+this.form_id+'_items tr[data-id="'+result.data[key].id+'"] [data="item-cancel-quick"]').click({form: this}, rdbButtonClick);
                        $('#'+this.form_id+'_items_mob tr[data-id="'+result.data[key].id+'"] [data="item-cancel-quick"]').click({form: this}, rdbButtonClick);
                        if (result.data[key].can_update) {
                            $('#'+this.form_id+'_items tr[data-id="'+result.data[key].id+'"] [data="item-edit"]').click({form: this}, rdbButtonClick).show();
                            $('#'+this.form_id+'_items_mob tr[data-id="'+result.data[key].id+'"] [data="item-edit"]').click({form: this}, rdbButtonClick).show();
                            $('#'+this.form_id+'_items tr[data-id="'+result.data[key].id+'"] [data="item-edit-quick"]').click({form: this}, rdbButtonClick).show();
                            $('#'+this.form_id+'_items_mob tr[data-id="'+result.data[key].id+'"] [data="item-edit-quick"]').click({form: this}, rdbButtonClick).show();
                        }
                        if (result.data[key].can_delete) {
                            $('#'+this.form_id+'_items tr[data-id="'+result.data[key].id+'"] [data="item-delete"]').click({form: this}, rdbButtonClick).show();
                            $('#'+this.form_id+'_items_mob tr[data-id="'+result.data[key].id+'"] [data="item-delete"]').click({form: this}, rdbButtonClick).show();
                        }
                    }
                    if (result.can_create) {
                        $('#'+this.form_id+'_form .rdb-button[data="item-add"]').show();
                        $('#'+this.form_id+'_form .rdb-button[data="item-add-quick"]').show();
                    } else {
                        $('#'+this.form_id+'_form .rdb-button[data="item-add"]').hide();
                        $('#'+this.form_id+'_form .rdb-button[data="item-add-quick"]').hide();
                    }
                    if (this.form_page > 1) {
                        $('#'+this.form_id+'_form .rdb-button[data="form-page-prev"]').show();
                    } else {
                        $('#'+this.form_id+'_form .rdb-button[data="form-page-prev"]').hide();
                    }
                    if (this.form_page*this.form_limit < result.total) {
                        $('#'+this.form_id+'_form .rdb-button[data="form-page-next"]').show();
                    } else {
                        $('#'+this.form_id+'_form .rdb-button[data="form-page-next"]').hide();
                    }
                    if (result.total > 0) {
                        $('#'+this.form_id+'_form .form-page-from').html((this.form_page-1)*this.form_limit + 1);
                    } else {
                        $('#'+this.form_id+'_form .form-page-from').html(0);
                    }    
                    if (this.form_page*this.form_limit < result.total) {
                        $('#'+this.form_id+'_form .form-page-to').html(this.form_page*this.form_limit);
                    } else {
                        $('#'+this.form_id+'_form .form-page-to').html(result.total);
                    }
                    $('#'+this.form_id+'_form .form-page').html(this.form_page);
                    $('#'+this.form_id+'_form .form-totalpage').html(Math.ceil(result.total/this.form_limit));
                    $('#'+this.form_id+'_form .form-total').html(result.total);
                } else if (result.status === 'error') {
                    this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                } else {
                    this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }    

    refreshListItem(item_id) {
        let key, map_class;
        $.ajax({
            url: this.app.api_base + this.urls.base+'/'+item_id,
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
                if (result.status === 'ok') {
                    for (key in this.list_fields) {
                        if ((this.list_fields[key].type === 'text')||(this.list_fields[key].type === 'textarea')||(this.list_fields[key].type === 'readonly')) {
                            if (this.list_fields[key].map !== undefined) {
                                if (this.list_fields[key].map[this.app.tables[this.form.code][result.data.id][this.list_fields[key].code]] !== undefined) {
                                    $('tr[data-'+this.item.code.replace(/_/g, '-')+'-id='+result.data.id+'] [data="'+this.list_fields[key].code+'"]').html(this.list_fields[key].map[this.app.tables[this.form.code][result.data.id][this.list_fields[key].code]].value);
                                } else {
                                    $('tr[data-'+this.item.code.replace(/_/g, '-')+'-id='+result.data.id+'] [data="'+this.list_fields[key].code+'"]').html(this.list_fields[key].nomatch);
                                }
                            } else {
                                $('tr[data-'+this.item.code.replace(/_/g, '-')+'-id="'+result.data.id+'"] [data="'+this.list_fields[key].code+'"]').html(result.data[this.list_fields[key].code]);
                            }
                        }
                        if (this.list_fields[key].type === 'glyphicon') {
                            map_class = '';
                            if (this.list_fields[key].map[result.data[this.list_fields[key].code]].class !== undefined ) {
                                map_class = ' '+this.list_fields[key].map[result.data[this.list_fields[key].code]].class;
                            }
                            if (this.list_fields[key].map[result.data[this.list_fields[key].code]] !== undefined) {
                                $('tr[data-'+this.item.code.replace(/_/g, '-')+'-id="'+result.data.id+'"] [data="'+this.list_fields[key].code+'"]').html('<span class="glyphicon glyphicon-'+this.list_fields[key].map[result.data[this.list_fields[key].code]].glyphicon+map_class+'" title="' + (this.list_fields[key].map[result.data[this.list_fields[key].code]]['title_'+this.app.settings.app_locale] || this.list_fields[key].map[result.data[this.list_fields[key].code]].title)+ '"></span>');
                            }
                        }
                    }
                } else if (result.status === 'error') {
                    this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                } else {
                    this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }    

    renderItemEdit() {
        let html, key, bkey, lkey, ikey, options, optkey, control, dependent_control, dependent_control2,
            dependent_control3, dependent_control_2, dependent_control_3, dependent_control2_2, dependent_control2_3, json,  data;
        $.ajax({
            url: this.app.api_base + this.urls.base+'/'+this.item_id,
            type: "GET",
            headers: this.app.getHeaders(),
            data: {
            },
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            context: this,
            success: function(result){
                if (result.status === 'ok') {
                    for (key in this.edit_fields) {
                        control = this.item.code+'_'+this.edit_fields[key].code+'_'+this.item_id+'_'+this.form_tag;
                        if (this.edit_fields[key].info !== undefined) {
                            $('label[for="' + control + '"] .rdb-button[data="side-info-show"]').click({helper: this.app.helpers['common'], text: this.edit_fields[key].info}, this.app.helpers['common'].rdbInfo);
                        }
                        if (this.edit_fields[key].type === 'select') {
                            if (this.edit_fields[key].init_function !== undefined) {
                                if (this.edit_fields[key].master_value !== undefined) {
                                    this.app.helpers[this.edit_fields[key].init_helper][this.edit_fields[key].init_function]('#'+control, this.edit_fields[key].master_value, result.data[this.edit_fields[key].code]);
                                } else {                                       
                                    this.app.helpers[this.edit_fields[key].init_helper][this.edit_fields[key].init_function]('#'+control, result.data[this.edit_fields[key].code]);
                                }    
                            } else {
                                $('#'+control).val(result.data[this.edit_fields[key].code]);
                            }
                            if (this.edit_fields[key].dependent_code !== undefined) {
                                dependent_control = this.item.code+'_'+this.edit_fields[key].dependent_code+'_'+this.item_id+'_'+this.form_tag;
                                data = {
                                    dependent_function: this.edit_fields[key].dependent_function,
                                    dependent_helper: this.edit_fields[key].dependent_helper,
                                    dependent_control: dependent_control,
                                    app: this.app
                                }
                                if (this.edit_fields[key].dependent_code2 !== undefined) {
                                    dependent_control2 = this.item.code+'_'+this.edit_fields[key].dependent_code2+'_'+this.item_id+'_'+this.form_tag;
                                    data.dependent_function2 = this.edit_fields[key].dependent_function2;
                                    data.dependent_helper2 = this.edit_fields[key].dependent_helper2;
                                    data.dependent_control2 = dependent_control2;
                                }
                                $('#'+control).change(data, function(event) {
                                    event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), '');
                                    if (event.data.dependent_control2 !== undefined) {
                                        event.data.app.helpers[event.data.dependent_helper2][event.data.dependent_function2]('#'+event.data.dependent_control2, '');
                                    }
                                });
                                this.app.helpers[this.edit_fields[key].dependent_helper][this.edit_fields[key].dependent_function]('#'+dependent_control, result.data[this.edit_fields[key].code], result.data[this.edit_fields[key].dependent_code]);
                            }
                            if (this.edit_fields[key].dependent_code_2 !== undefined) {
                                dependent_control_2 = this.item.code+'_'+this.edit_fields[key].dependent_code_2+'_'+this.item_id+'_'+this.form_tag;
                                $('#'+control).change({
                                    dependent_function: this.edit_fields[key].dependent_function_2,
                                    dependent_helper: this.edit_fields[key].dependent_helper_2,
                                    dependent_control: dependent_control_2,
                                    app: this.app
                                }, function(event) {
                                    event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), '');
                                });
                                this.app.helpers[this.edit_fields[key].dependent_helper_2][this.edit_fields[key].dependent_function_2]('#'+dependent_control_2, result.data[this.edit_fields[key].code], result.data[this.edit_fields[key].dependent_code_2]);
                            }
                            if (this.edit_fields[key].dependent_code_3 !== undefined) {
                                dependent_control_3 = this.item.code+'_'+this.edit_fields[key].dependent_code_3+'_'+this.item_id+'_'+this.form_tag;
                                $('#'+control).change({
                                    dependent_function: this.edit_fields[key].dependent_function_3,
                                    dependent_helper: this.edit_fields[key].dependent_helper_3,
                                    dependent_control: dependent_control_3,
                                    app: this.app
                                }, function(event) {
                                    event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), '');
                                });
                                this.app.helpers[this.edit_fields[key].dependent_helper_3][this.edit_fields[key].dependent_function_3]('#'+dependent_control_3, result.data[this.edit_fields[key].code], result.data[this.edit_fields[key].dependent_code_3]);
                            }
                            if (this.edit_fields[key].dependent_code2 !== undefined) {
                                dependent_control2 = this.item.code+'_'+this.edit_fields[key].dependent_code2+'_'+this.item_id+'_'+this.form_tag;
                                $('#'+dependent_control).change({
                                    dependent_function: this.edit_fields[key].dependent_function2,
                                    dependent_helper: this.edit_fields[key].dependent_helper2,
                                    dependent_control: dependent_control2,
                                    app: this.app
                                }, function(event) {
                                    event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), '');
                                });
                                this.app.helpers[this.edit_fields[key].dependent_helper2][this.edit_fields[key].dependent_function2]('#'+dependent_control2, result.data[this.edit_fields[key].dependent_code], result.data[this.edit_fields[key].dependent_code2]);
                            }
                            if (this.edit_fields[key].dependent_code2_2 !== undefined) {
                                dependent_control2_2 = this.item.code+'_'+this.edit_fields[key].dependent_code2_2+'_'+this.item_id+'_'+this.form_tag;
                                $('#'+dependent_control).change({
                                    dependent_function: this.edit_fields[key].dependent_function2_2,
                                    dependent_helper: this.edit_fields[key].dependent_helper2_2,
                                    dependent_control: dependent_control2_2,
                                    app: this.app
                                }, function(event) {
                                    event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), '');
                                });
                                this.app.helpers[this.edit_fields[key].dependent_helper2_2][this.edit_fields[key].dependent_function2_2]('#'+dependent_control2_2, result.data[this.edit_fields[key].dependent_code], result.data[this.edit_fields[key].dependent_code2_2]);
                            }
                            if (this.edit_fields[key].dependent_code2_3 !== undefined) {
                                dependent_control2_3 = this.item.code+'_'+this.edit_fields[key].dependent_code2_3+'_'+this.item_id+'_'+this.form_tag;
                                $('#'+dependent_control).change({
                                    dependent_function: this.edit_fields[key].dependent_function2_3,
                                    dependent_helper: this.edit_fields[key].dependent_helper2_3,
                                    dependent_control: dependent_control2_3,
                                    app: this.app
                                }, function(event) {
                                    event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), '');
                                });
                                this.app.helpers[this.edit_fields[key].dependent_helper2_3][this.edit_fields[key].dependent_function2_3]('#'+dependent_control2_3, result.data[this.edit_fields[key].dependent_code], result.data[this.edit_fields[key].dependent_code2_3]);
                            }
                            if (this.edit_fields[key].dependent_code3 !== undefined) {
                                dependent_control3 = this.item.code+'_'+this.edit_fields[key].dependent_code3+'_'+this.item_id+'_'+this.form_tag;
                                $('#'+dependent_control2).change({
                                    dependent_function: this.edit_fields[key].dependent_function3,
                                    dependent_helper: this.edit_fields[key].dependent_helper3,
                                    dependent_control: dependent_control3,
                                    app: this.app
                                }, function(event) {
                                    event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), '');
                                });
                                this.app.helpers[this.edit_fields[key].dependent_helper3][this.edit_fields[key].dependent_function3]('#'+dependent_control3, result.data[this.edit_fields[key].dependent_code2], result.data[this.edit_fields[key].dependent_code3]);
                            }                            
                        }
                        if (this.edit_fields[key].type === 'multiselect') {
                            options = [];
                            for (optkey in result.data[this.edit_fields[key].code]) {
                                options.push(result.data[this.edit_fields[key].code][optkey].id);
                            }
                            this.app.helpers[this.edit_fields[key].init_helper][this.edit_fields[key].init_function]('#'+control, options);
                        }
                        if ((this.edit_fields[key].type === 'text')||(this.edit_fields[key].type === 'textarea')||(this.edit_fields[key].type === 'hidden')) {
                            $('#'+control).val(result.data[this.edit_fields[key].code]);
                        }    
                        if (this.edit_fields[key].type === 'readonly') {
                            $('#'+control).html(result.data[this.edit_fields[key].code]);
                        }
                        if (this.edit_fields[key].type === 'json') {
                            try {
                                json = JSON.parse(result.data[this.edit_fields[key].code]);
                                if (json !== null) {
                                    json = JSON.stringify(json, null, 4);
                                } else {
                                    json = '';
                                }
                            } catch(e) {
                                json = result.data[this.edit_fields[key].code];
                            }
                            if (json) {
                                $('#' + control).html(json);
                            }
                        }
                        if (this.edit_fields[key].type === 'object') {
                            try {
                                json = result.data[this.edit_fields[key].code];
                                if (json !== null) {
                                    json = JSON.stringify(json, null, 4);
                                } else {
                                    json = '';
                                }
                            } catch(e) {
                                json = result.data[this.edit_fields[key].code];
                            }
                            if (json) {
                                $('#' + control).html(json);
                            }
                        }
                        if (this.edit_fields[key].type === 'checkbox') {
                            if (result.data[this.edit_fields[key].code] === 1) {
                                $('#'+control).prop('checked', true);
                            } else {
                                $('#'+control).prop('checked', false);
                            }    
                        }    
                        if (this.edit_fields[key].type === 'block') {
                            if (this.edit_fields[key].edit_function !== undefined) {
                                this.app.helpers[this.edit_fields[key].edit_helper][this.edit_fields[key].edit_function]({
                                    form_id: this.form_id,
                                    block_field: this.edit_fields[key],
                                    block_code: this.edit_fields[key].block_code,
                                    block_suffix: '',
                                    field_prefix: '',
                                    parent_block_tag_suffix: '',
                                    result: (this.edit_fields[key].result_code !==undefined) ? result.data[this.edit_fields[key].result_code] : result.data[this.edit_fields[key].code]
                                });
                            }
                        }    
                        if (this.edit_fields[key].type === 'blockarray') {
                            if (this.edit_fields[key].edit_function !== undefined) {
                                for (bkey in result.data[this.edit_fields[key].code]) {
                                    this.app.helpers[this.edit_fields[key].edit_helper][this.edit_fields[key].edit_function]({
                                        form_id: this.form_id,
                                        block_field: this.edit_fields[key],
                                        block_key: bkey,
                                        block_code: this.edit_fields[key].block_code,
                                        block_suffix: '',
                                        field_prefix: '',
                                        parent_block_tag_suffix: '',
                                        result: result.data[this.edit_fields[key].code][bkey]
                                    });
                                }    
                            }
                        }    
                        if (this.edit_fields[key].type === 'search') {
                            $('#'+control).val(result.data[this.edit_fields[key].code]);
                            if (result.data[this.edit_fields[key].relation] !== null) {
                                for (lkey in this.app.settings.forms[this.edit_fields[key].form_code]['list_fields']) {
                                    $('#'+this.item.code+'_'+this.edit_fields[key].relation+'_'+this.app.settings.forms[this.edit_fields[key].form_code]['list_fields'][lkey].code+'_'+this.item_id+'_'+this.form_tag).val(result.data[this.edit_fields[key].relation][this.app.settings.forms[this.edit_fields[key].form_code]['list_fields'][lkey].code]);
                                }
                            }
                            $('#'+this.form_id+'_form [data="search-create"][data-code="'+this.edit_fields[key].code+'"]').click({form: this}, this.rdbButtonClick);
                            $('#'+this.form_id+'_form [data="search-clear"][data-code="'+this.edit_fields[key].code+'"]').click({form: this}, this.rdbButtonClick);
                            $('#'+this.form_id+'_form [data="search-search"][data-code="'+this.edit_fields[key].code+'"]').click({form: this}, this.rdbButtonClick);
                        }    
                        if (this.edit_fields[key].type === 'items') {
                            $('#'+this.form_id+'_form .item-items[data-form-code="'+this.edit_fields[key].form_code+'"][data-field-code="'+this.edit_fields[key].code+'"] .rdb-button[data="item-add"]').click({form: this}, this.rdbButtonClick);
                            $('#'+this.form_id+'_form .item-items[data-form-code="'+this.edit_fields[key].form_code+'"][data-field-code="'+this.edit_fields[key].code+'"] .rdb-button[data="item-add-quick"]').click({form: this}, this.rdbButtonClick);    
                            $('#'+this.item.code+'_'+this.edit_fields[key].code+'_items_'+this.item_id+'_'+this.form_tag).html('');
                            for (ikey in result.data[this.edit_fields[key].code]) {
                                html = this.app.settings.templates[this.app.settings.forms[this.edit_fields[key].form_code].templates.item];
                                html = html.replace(new RegExp('#id#', 'g'), result.data[this.edit_fields[key].code][ikey].id);
                                $('#'+this.item.code+'_'+this.edit_fields[key].code+'_items_'+this.item_id+'_'+this.form_tag).append(html);
                                for (lkey in this.app.settings.forms[this.edit_fields[key].form_code].list_fields) {
                                    if ((this.app.settings.forms[this.edit_fields[key].form_code].list_fields[lkey].type === 'text')||(this.app.settings.forms[this.edit_fields[key].form_code].list_fields[lkey].type === 'textarea')) {
                                        $('#'+this.item.code+'_'+this.edit_fields[key].code+'_items_'+this.item_id+'_'+this.form_tag).find('[data-id="'+result.data[this.edit_fields[key].code][ikey].id+'"] [data="'+this.app.settings.forms[this.edit_fields[key].form_code].list_fields[lkey].code+'"]').html(result.data[this.edit_fields[key].code][ikey][this.app.settings.forms[this.edit_fields[key].form_code].list_fields[lkey].code]);
                                    }                            
                                }
                                if (this.app.settings.forms[this.edit_fields[key].form_code].view_fields !== undefined) {
                                    $('#'+this.item.code+'_'+this.edit_fields[key].code+'_items_'+this.item_id+'_'+this.form_tag).find('[data-id="'+result.data[this.edit_fields[key].code][ikey].id+'"] [data="item-view"]').attr('data-code', this.edit_fields[key].code).click({form: this}, this.rdbButtonClick).show();
                                }
                                $('#'+this.item.code+'_'+this.edit_fields[key].code+'_items_'+this.item_id+'_'+this.form_tag).find('[data-id="'+result.data[this.edit_fields[key].code][ikey].id+'"] [data="item-edit-quick"]').attr('data-code', this.edit_fields[key].code).click({form: this}, this.rdbButtonClick).show();
                                $('#'+this.item.code+'_'+this.edit_fields[key].code+'_items_'+this.item_id+'_'+this.form_tag).find('[data-id="'+result.data[this.edit_fields[key].code][ikey].id+'"] [data="item-edit"]').attr('data-code', this.edit_fields[key].code).click({form: this}, this.rdbButtonClick).show();
                                $('#'+this.item.code+'_'+this.edit_fields[key].code+'_items_'+this.item_id+'_'+this.form_tag).find('[data-id="'+result.data[this.edit_fields[key].code][ikey].id+'"] [data="item-delete"]').attr('data-code', this.edit_fields[key].code).click({form: this}, this.rdbButtonClick).show();
                                $('#'+this.item.code+'_'+this.edit_fields[key].code+'_items_'+this.item_id+'_'+this.form_tag).find('[data-id="'+result.data[this.edit_fields[key].code][ikey].id+'"] [data="item-save-quick"]').attr('data-code', this.edit_fields[key].code).click({form: this}, this.rdbButtonClick);
                                $('#'+this.item.code+'_'+this.edit_fields[key].code+'_items_'+this.item_id+'_'+this.form_tag).find('[data-id="'+result.data[this.edit_fields[key].code][ikey].id+'"] [data="item-cancel-quick"]').attr('data-code', this.edit_fields[key].code).click({form: this}, this.rdbButtonClick);
                            }    
                        }    
                    }
                    $('#'+this.form_id+'_form [data="item-save"]').click({form: this}, this.rdbButtonClick);
                    $('#'+this.form_id+'_form [data="item-cancel"]').click({form: this}, this.rdbButtonClick);
                } else if (result.status === 'error') {
                    this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                } else {
                    this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
        return false;
    }

    renderItemView() {
        let key, lkey, ikey, options, control, json, map_class;
        $.ajax({
            url: this.app.api_base + this.urls.base+'/'+this.item_id,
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
                if (result.status === 'ok') {
                    for (key in this.view_fields) {
                        control = this.item.code+'_'+this.view_fields[key].code+'_view_'+this.item_id+'_'+this.form_tag;
                        if ((this.view_fields[key].type === 'text')||(this.view_fields[key].type === 'textarea')) {
                            $('#'+control).html(result.data[this.view_fields[key].code]);
                        }
                        if (this.view_fields[key].type === 'json') {
                            try {
                                json = JSON.parse(result.data[this.view_fields[key].code]);
                                if (json !== null) {
                                    json = JSON.stringify(json, null, 4);
                                } else {
                                    json = '';
                                }
                            } catch(e) {
                                json = result.data[this.view_fields[key].code];
                            }
                            if (json) {
                                $('#' + control).html($('<pre>').text(json));
                            }
                        }
                        if (this.view_fields[key].type === 'object') {
                            try {
                                json = result.data[this.view_fields[key].code];
                                if (json !== null) {
                                    json = JSON.stringify(json, null, 4);
                                } else {
                                    json = '';
                                }
                            } catch(e) {
                                json = result.data[this.view_fields[key].code];
                            }
                            if (json) {
                                $('#' + control).html($('<pre>').text(json));
                            }
                        }
                        if (this.view_fields[key].type === 'glyphicon') {
                            if (this.view_fields[key].map[result.data[this.view_fields[key].code]] !== undefined) {
                                map_class = '';
                                if (this.view_fields[key].map[result.data[this.view_fields[key].code]].class !== undefined ) {
                                    map_class = ' '+this.view_fields[key].map[result.data[this.view_fields[key].code]].class;
                                }
                                $('#'+control).html('<span class="glyphicon glyphicon-'+this.view_fields[key].map[result.data[this.view_fields[key].code]].glyphicon+map_class+'"></span>');
                            }
                        }
                    }
                    for (key in this.actions) {
                        if (this.actions[key].type === 'form') {
                            $('#'+this.form_id+'_form [data="item-action"][data-code="'+this.actions[key].code+'"]').click({form: this, action: this.actions[key]}, this.rdbButtonClick);
                        }    
                        if (this.actions[key].type === 'import') {
                            $('#'+this.form_id+'_form [data="item-action"][data-code="'+this.actions[key].code+'"]').click({form: this, action: this.actions[key]}, this.rdbButtonClick);
                        }
                        if (this.actions[key].type === 'export') {
                            $('#'+this.form_id+'_form [data="item-action"][data-code="'+this.actions[key].code+'"]').click({form: this, action: this.actions[key]}, this.rdbButtonClick);
                        }
                        if (this.actions[key].type === 'api') {
                            if (result.data.can_update) {
                                $('#' + this.form_id + '_form [data="item-action"][data-code="' + this.actions[key].code + '"]').click({
                                    form: this,
                                    action: this.actions[key]
                                }, this.rdbButtonClick).show();
                            } else {
                                $('#' + this.form_id + '_form [data="item-action"][data-code="' + this.actions[key].code + '"]').hide();
                            }
                        }
                        if (this.actions[key].type === 'confirm_api') {
                            if (result.data.can_update) {
                                $('#' + this.form_id + '_form [data="item-action"][data-code="' + this.actions[key].code + '"]').click({
                                    form: this,
                                    action: this.actions[key]
                                }, this.rdbButtonClick).show();
                            } else {
                                $('#' + this.form_id + '_form [data="item-action"][data-code="' + this.actions[key].code + '"]').hide();
                            }
                        }
                    }
                    $('#'+this.form_id+'_form [data="item-edit"]').click({form: this}, this.rdbButtonClick);
                    $('#'+this.form_id+'_form [data="item-close"]').click({form: this}, this.rdbButtonClick);
                } else if (result.status === 'error') {
                    this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                } else {
                    this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
        return false;
    }

    editItemQuick(item_id, items_form_code, items_field_code) {
        let key, mkey, items_id, items_id_mob, list_fields, view_fields, table;
        if (this.form_type === 'item-list') {
            items_id = this.form_id+'_items';
            items_id_mob = this.form_id+'_items_mob';
            list_fields = this.list_fields;
            view_fields = this.view_fields;
            table = this.app.tables[this.form.code];
        } else if (this.form_type === 'item-edit') {
            items_id = this.item.code+'_'+items_field_code+'_items_'+this.item_id+'_'+this.form_tag;
            items_id_mob = this.item.code+'_'+items_field_code+'_items_mob_'+this.item_id+'_'+this.form_tag;
            list_fields = this.app.settings.forms[items_form_code].list_fields;
            view_fields = this.app.settings.forms[items_form_code].view_fields;
            table = this.app.tables[this.form.code][this.item_id][items_field_code];
        }    
        for (key in list_fields) {
            if (list_fields[key].type === 'text') {
                if (list_fields[key].edit_type === 'select') {
                    $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html('<select class="form-control input-sm"></select>');
                    $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html('<select class="form-control input-sm"></select>');
                    if (list_fields[key].init_function !== undefined) {
                        if (list_fields[key].master_code !== undefined) {
                            this.app.helpers[list_fields[key].init_helper][list_fields[key].init_function]('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] select', table[item_id][list_fields[key].master_code], table[item_id][list_fields[key].edit_code]);
                            this.app.helpers[list_fields[key].init_helper][list_fields[key].init_function]('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] select', table[item_id][list_fields[key].master_code], table[item_id][list_fields[key].edit_code]);
                        } else if (list_fields[key].master_value !== undefined) {
                            this.app.helpers[list_fields[key].init_helper][list_fields[key].init_function]('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] select', list_fields[key].master_value, table[item_id][list_fields[key].edit_code]);
                            this.app.helpers[list_fields[key].init_helper][list_fields[key].init_function]('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] select', list_fields[key].master_value, table[item_id][list_fields[key].edit_code]);
                        } else {
                            this.app.helpers[list_fields[key].init_helper][list_fields[key].init_function]('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] select', table[item_id][list_fields[key].edit_code]);
                            this.app.helpers[list_fields[key].init_helper][list_fields[key].init_function]('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] select', table[item_id][list_fields[key].edit_code]);
                        }
                    } else {
                        for (mkey in list_fields[key].map) {
                            $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] select').append(new Option(list_fields[key].map[mkey].value, mkey));
                            $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] select').append(new Option(list_fields[key].map[mkey].value, mkey));
                        }
                        $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] select').val(table[item_id][list_fields[key].code]);
                        $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] select').val(table[item_id][list_fields[key].code]);
                    }
                } else {
                    $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html('<input type="text" class="form-control input-sm" value="">');
                    $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html('<input type="text" class="form-control input-sm" value="">');
                    $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] input').val(table[item_id][list_fields[key].code]);
                    $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] input').val(table[item_id][list_fields[key].code]);
                }
            }
        }
        if (view_fields !== undefined) {
            $('#'+items_id+' tr[data-id="'+item_id+'"] [data="item-view"]').hide();
            $('#'+items_id_mob+' tr[data-id="'+item_id+'"] [data="item-view"]').hide();
        }
        $('#'+items_id+' tr[data-id='+item_id+'] [data="item-edit-quick"]').hide();
        $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="item-edit-quick"]').hide();
        $('#'+items_id+' tr[data-id='+item_id+'] [data="item-edit"]').hide();
        $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="item-edit"]').hide();
        $('#'+items_id+' tr[data-id='+item_id+'] [data="item-delete"]').hide();
        $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="item-delete"]').hide();
        $('#'+items_id+' tr[data-id='+item_id+'] [data="item-save-quick"]').show();
        $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="item-save-quick"]').show();
        $('#'+items_id+' tr[data-id='+item_id+'] [data="item-cancel-quick"]').show();
        $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="item-cancel-quick"]').show();
        return false;
    }

    renderItemNew() {
        let key, value, dep_value, dep_value2, dep_value3, options, parent_form, parent_id, parent_type;
        let control, default_control, dependent_control, dependent_control2, dependent_control3,
            dependent_default_control, dependent_default_control2, dependent_default_control3,
            dependent_control_2, dependent_control_3, dependent_control2_2, dependent_control2_3,
            dependent_default_control_2, dependent_default_control_3, dependent_default_control2_2, dependent_default_control2_3,
            dep_value_2, dep_value_3, dep_value2_2, dep_value2_3, data;
        if (this.parent_id !== undefined) {
            parent_form = this.app.forms[this.parent_id];
        } else {
            parent_form = {};
        }
        parent_id = this.parent_id;
        if (this.app.forms[parent_id] !== undefined) {
            parent_type = this.app.forms[parent_id].form_type;
        }
        for (key in this.edit_fields) {
            control = this.item.code+'_'+this.edit_fields[key].code+'_'+this.item_id+'_'+this.form_tag;
            if (parent_type === 'item-list') {
                if (this.edit_fields[key].default_code !== undefined) {
                    default_control = 'f_'+this.item.code+'_'+this.edit_fields[key].default_code+'_'+parent_form.form_tag;
                    value = $('#'+default_control).val();
                } else {
                    value = undefined;
                }
                if (this.edit_fields[key].default_value !== undefined) {
                    value = this.edit_fields[key].default_value
                }
            }
            if (this.edit_fields[key].info !== undefined) {
                $('label[for="' + control + '"] .rdb-button[data="side-info-show"]').click({helper: this.app.helpers['common'], text: this.edit_fields[key].info}, this.app.helpers['common'].rdbInfo);
            }
            if (this.edit_fields[key].type === 'select') {
                if (this.edit_fields[key].init_function !== undefined) {
                    if (this.edit_fields[key].master_value !== undefined) {
                        this.app.helpers[this.edit_fields[key].init_helper][this.edit_fields[key].init_function]('#'+control, this.edit_fields[key].master_value, value);
                    } else {    
                        this.app.helpers[this.edit_fields[key].init_helper][this.edit_fields[key].init_function]('#'+control, value);
                    }    
                } else {
                    $('#'+control).val(value);
                }
                if (this.edit_fields[key].dependent_code !== undefined) {
                    dependent_control = this.item.code+'_'+this.edit_fields[key].dependent_code+'_'+this.item_id+'_'+this.form_tag;
                    data = {
                        dependent_function: this.edit_fields[key].dependent_function,
                        dependent_helper: this.edit_fields[key].dependent_helper,
                        dependent_control: dependent_control,
                        app: this.app
                    }
                    if (this.edit_fields[key].dependent_code2 !== undefined) {
                        dependent_control2 = this.item.code+'_'+this.edit_fields[key].dependent_code2+'_'+this.item_id+'_'+this.form_tag;
                        data.dependent_function2 = this.edit_fields[key].dependent_function2;
                        data.dependent_helper2 = this.edit_fields[key].dependent_helper2;
                        data.dependent_control2 = dependent_control2;
                    }
                    $('#'+control).change(data, function(event) {
                        event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), undefined);
                        if (event.data.dependent_control2 !== undefined) {
                            event.data.app.helpers[event.data.dependent_helper2][event.data.dependent_function2]('#'+event.data.dependent_control2, undefined);
                        }
                    });
                    if (this.edit_fields[key].dependent_default_code !== undefined) {
                        dependent_default_control = 'f_'+this.item.code+'_'+this.edit_fields[key].dependent_default_code+'_'+parent_form.form_tag;
                        dep_value = $('#'+dependent_default_control).val();
                    } else {
                        dep_value = undefined;
                    }
                    this.app.helpers[this.edit_fields[key].dependent_helper][this.edit_fields[key].dependent_function]('#'+dependent_control, value, dep_value);
                }
                if (this.edit_fields[key].dependent_code_2 !== undefined) {
                    dependent_control_2 = this.item.code+'_'+this.edit_fields[key].dependent_code_2+'_'+this.item_id+'_'+this.form_tag;
                    $('#'+control).change({
                        dependent_function: this.edit_fields[key].dependent_function_2,
                        dependent_helper: this.edit_fields[key].dependent_helper_2,
                        dependent_control: dependent_control_2,
                        app: this.app
                    }, function(event) {
                        event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), undefined);
                    });
                    if (this.edit_fields[key].dependent_default_code_2 !== undefined) {
                        dependent_default_control_2 = 'f_'+this.item.code+'_'+this.edit_fields[key].dependent_default_code_2+'_'+parent_form.form_tag;
                        dep_value_2 = $('#'+dependent_default_control_2).val();
                    } else {
                        dep_value_2 = undefined;
                    }
                    this.app.helpers[this.edit_fields[key].dependent_helper_2][this.edit_fields[key].dependent_function_2]('#'+dependent_control_2, value, dep_value_2);
                }
                if (this.edit_fields[key].dependent_code_3 !== undefined) {
                    dependent_control_3 = this.item.code+'_'+this.edit_fields[key].dependent_code_3+'_'+this.item_id+'_'+this.form_tag;
                    $('#'+control).change({
                        dependent_function: this.edit_fields[key].dependent_function_3,
                        dependent_helper: this.edit_fields[key].dependent_helper_3,
                        dependent_control: dependent_control_3,
                        app: this.app
                    }, function(event) {
                        event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), undefined);
                    });
                    if (this.edit_fields[key].dependent_default_code_3 !== undefined) {
                        dependent_default_control_3 = 'f_'+this.item.code+'_'+this.edit_fields[key].dependent_default_code_3+'_'+parent_form.form_tag;
                        dep_value_3 = $('#'+dependent_default_control_3).val();
                    } else {
                        dep_value_3 = undefined;
                    }
                    this.app.helpers[this.edit_fields[key].dependent_helper_3][this.edit_fields[key].dependent_function_3]('#'+dependent_control_3, value, dep_value_3);
                }
                if (this.edit_fields[key].dependent_code2 !== undefined) {
                    dependent_control2 = this.item.code+'_'+this.edit_fields[key].dependent_code2+'_'+this.item_id+'_'+this.form_tag;
                    $('#'+dependent_control).change({
                        dependent_function: this.edit_fields[key].dependent_function2,
                        dependent_helper: this.edit_fields[key].dependent_helper2,
                        dependent_control: dependent_control2,
                        app: this.app
                    }, function(event) {
                        event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), undefined);
                    });
                    if (this.edit_fields[key].dependent_default_code2 !== undefined) {
                        dependent_default_control2 = 'f_'+this.item.code+'_'+this.edit_fields[key].dependent_default_code2+'_'+parent_form.form_tag;
                        dep_value2 = $('#'+dependent_default_control2).val();
                    } else {
                        dep_value2 = undefined;
                    }
                    this.app.helpers[this.edit_fields[key].dependent_helper2][this.edit_fields[key].dependent_function2]('#'+dependent_control2, dep_value, dep_value2);
                }
                if (this.edit_fields[key].dependent_code2_2 !== undefined) {
                    dependent_control2_2 = this.item.code+'_'+this.edit_fields[key].dependent_code2_2+'_'+this.item_id+'_'+this.form_tag;
                    $('#'+dependent_control).change({
                        dependent_function: this.edit_fields[key].dependent_function2_2,
                        dependent_helper: this.edit_fields[key].dependent_helper2_2,
                        dependent_control: dependent_control2_2,
                        app: this.app
                    }, function(event) {
                        event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), undefined);
                    });
                    if (this.edit_fields[key].dependent_default_code2_2 !== undefined) {
                        dependent_default_control2_2 = 'f_'+this.item.code+'_'+this.edit_fields[key].dependent_default_code2_2+'_'+parent_form.form_tag;
                        dep_value2_2 = $('#'+dependent_default_control2_2).val();
                    } else {
                        dep_value2_2 = undefined;
                    }
                    this.app.helpers[this.edit_fields[key].dependent_helper2_2][this.edit_fields[key].dependent_function2_2]('#'+dependent_control2_2, dep_value, dep_value2_2);
                }
                if (this.edit_fields[key].dependent_code2_3 !== undefined) {
                    dependent_control2_3 = this.item.code+'_'+this.edit_fields[key].dependent_code2_3+'_'+this.item_id+'_'+this.form_tag;
                    $('#'+dependent_control).change({
                        dependent_function: this.edit_fields[key].dependent_function2_3,
                        dependent_helper: this.edit_fields[key].dependent_helper2_3,
                        dependent_control: dependent_control2_3,
                        app: this.app
                    }, function(event) {
                        event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), undefined);
                    });
                    if (this.edit_fields[key].dependent_default_code2_3 !== undefined) {
                        dependent_default_control2_3 = 'f_'+this.item.code+'_'+this.edit_fields[key].dependent_default_code2_3+'_'+parent_form.form_tag;
                        dep_value2_3 = $('#'+dependent_default_control2_3).val();
                    } else {
                        dep_value2_3 = undefined;
                    }
                    this.app.helpers[this.edit_fields[key].dependent_helper2_3][this.edit_fields[key].dependent_function2_3]('#'+dependent_control2_3, dep_value, dep_value2_3);
                }
                if (this.edit_fields[key].dependent_code3 !== undefined) {
                    dependent_control3 = this.item.code+'_'+this.edit_fields[key].dependent_code3+'_'+this.item_id+'_'+this.form_tag;
                    $('#'+dependent_control2).change({
                        dependent_function: this.edit_fields[key].dependent_function3,
                        dependent_helper: this.edit_fields[key].dependent_helper3,
                        dependent_control: dependent_control3,
                        app: this.app
                    }, function(event) {
                        event.data.app.helpers[event.data.dependent_helper][event.data.dependent_function]('#'+event.data.dependent_control, $(this).val(), undefined);
                    });
                    if (this.edit_fields[key].dependent_default_code3 !== undefined) {
                        dependent_default_control3 = 'f_'+this.item.code+'_'+this.edit_fields[key].dependent_default_code3+'_'+parent_form.form_tag;
                        dep_value3 = $('#'+dependent_default_control3).val();
                    } else {
                        dep_value3 = undefined;
                    }
                    this.app.helpers[this.edit_fields[key].dependent_helper3][this.edit_fields[key].dependent_function3]('#'+dependent_control3, dep_value2, dep_value3);
                }
            }
            if (this.edit_fields[key].type === 'multiselect') {
                options = [];
                this.app.helpers[this.edit_fields[key].init_helper][this.edit_fields[key].init_function]('#'+control, options);
            }
            if ((this.edit_fields[key].type === 'text')||(this.edit_fields[key].type === 'textarea')||(this.edit_fields[key].type === 'hidden')) {
                $('#'+control).val(value);
            }
            if ((this.edit_fields[key].type === 'block')||(this.edit_fields[key].type === 'blockarray')) {
                if (this.edit_fields[key].new_function !== undefined) {
                    this.app.helpers[this.edit_fields[key].new_helper][this.edit_fields[key].new_function]({
                        form_id: this.form_id,
                        form: this,
                        block_field: this.edit_fields[key],
                        block_code: this.edit_fields[key].block_code,
                        block_suffix: '',
                        field_prefix: '',
                        parent_block_tag_suffix: ''
                    });
                }
            }    
            if (this.edit_fields[key].type === 'search') {
                $('#'+this.form_id+'_form [data="search-create"][data-code="'+this.edit_fields[key].code+'"]').hide();
                $('#'+this.form_id+'_form [data="search-clear"][data-code="'+this.edit_fields[key].code+'"]').click({form: this}, this.rdbButtonClick);
                $('#'+this.form_id+'_form [data="search-search"][data-code="'+this.edit_fields[key].code+'"]').click({form: this}, this.rdbButtonClick);
            }    
        }    
        $('#'+this.form_id+'_form [data="item-save"]').click({form: this}, this.rdbButtonClick);
        $('#'+this.form_id+'_form [data="item-cancel"]').click({form: this}, this.rdbButtonClick);
        return false;
    }

    newItemQuick(items_form_code, items_field_code) {
        let data, key, html, html_mob, value, map_class, default_control, items_id, items_id_mob, list_fields, view_fields, quick_fields,
            edit_fields, table, urls_base, templates_item;
        data = {};
        if (this.form_type === 'item-list') {
            items_id = this.form_id+'_items';
            items_id_mob = this.form_id+'_items_mob';
            list_fields = this.list_fields;
            view_fields = this.view_fields;
            quick_fields = this.quick_fields;
            edit_fields = this.edit_fields;
            table = this.app.tables[this.form.code];
            urls_base = this.urls.base;
            if (this.app.tables[this.form.code] === undefined) {
                this.app.tables[this.form.code] = {};
            }
            table = this.app.tables[this.form.code];
            templates_item = this.templates.item;
            for (key in quick_fields) {
                value = '';
                if (quick_fields[key].default_code !== undefined) {
                    default_control = 'f_'+this.item.code+'_'+quick_fields[key].default_code+'_'+this.form_tag;
                    value = $('#'+default_control).val();
                } else {
                    if (quick_fields[key].default_value !== undefined) {
                        value = quick_fields[key].default_value;
                    }
                }
                if (quick_fields[key].required) {
                    if (value.length === 0) {
                        alert('Please select '+quick_fields[key].default_title+'.');
                        return;
                    }    
                }
                data[quick_fields[key].code] = value;
            }    
        } else if (this.form_type === 'item-edit') {
            items_id = this.item.code+'_'+items_field_code+'_items_'+this.item_id+'_'+this.form_tag;
            items_id_mob = this.item.code+'_'+items_field_code+'_items_mob_'+this.item_id+'_'+this.form_tag;
            list_fields = this.app.settings.forms[items_form_code].list_fields;
            view_fields = this.app.settings.forms[items_form_code].view_fields;
            quick_fields = this.app.settings.forms[items_form_code].quick_fields;
            edit_fields = this.app.settings.forms[items_form_code].edit_fields;
            table = this.app.tables[this.form.code][this.item_id][items_field_code];
            urls_base = this.app.settings.forms[items_form_code].urls.base;
            table = this.app.tables[this.form.code][this.item_id][items_field_code];
            templates_item = this.app.settings.forms[items_form_code].templates.item;
            for (key in quick_fields) {
                value = '';
                if (quick_fields[key].default_value !== undefined) {
                    value = quick_fields[key].default_value;
                }
                if (quick_fields[key].master_id) {
                    value = this.item_id;
                }
                data[quick_fields[key].code] = value;
            }    
            for (key in edit_fields) {
                if (edit_fields[key].type === 'hidden') {
                    if (edit_fields[key].master_id) {
                        data[edit_fields[key].code] = this.item_id;
                    }    
                }
            }    
        }    
        $.ajax({
            url: this.app.api_base + urls_base,
            type: "POST",
            data: JSON.stringify(data),
            contentType: "application/json; charset=utf-8",
            dataType: "json",
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            context: this,
            success: function(result){
                if (result.status === 'ok') {
                    table[result.data.id] = result.data;
                    html = this.app.settings.templates[templates_item];
                    html = html.replace(new RegExp('#id#', 'g'), result.data.id);
                    $('#'+items_id).append(html);
                    html_mob = this.app.settings.templates[templates_item + '_mob'];
                    html_mob = html_mob.replace(new RegExp('#id#', 'g'), result.data.id);
                    $('#'+items_id_mob).append(html_mob);
                    for (key in list_fields) {
                        if ((list_fields[key].type === 'text')||(list_fields[key].type === 'textarea')||(list_fields[key].type === 'readonly')) {
                            if (list_fields[key].map !== undefined) {
                                if (list_fields[key].map[table[result.data.id][list_fields[key].code]] !== undefined) {
                                    $('#'+items_id+' tr[data-id='+result.data.id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].map[table[result.data.id][list_fields[key].code]].value);
                                    $('#'+items_id_mob+' tr[data-id='+result.data.id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].map[table[result.data.id][list_fields[key].code]].value);
                                } else {
                                    $('#'+items_id+' tr[data-id='+result.data.id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].nomatch);
                                    $('#'+items_id_mob+' tr[data-id='+result.data.id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].nomatch);
                                }
                            } else {
                                $('#'+items_id+' tr[data-id="'+result.data.id+'"] [data="'+list_fields[key].code+'"]').html(result.data[list_fields[key].code]);
                                $('#'+items_id_mob+' tr[data-id="'+result.data.id+'"] [data="'+list_fields[key].code+'"]').html(result.data[list_fields[key].code]);
                            }
                        }
                        if (list_fields[key].type === 'glyphicon') {
                            map_class = '';
                            if (list_fields[key].map[result.data[list_fields[key].code]].class !== undefined ) {
                                map_class = ' '+list_fields[key].map[result.data[list_fields[key].code]].class;
                            }
                            if (list_fields[key].map[result.data[list_fields[key].code]] !== undefined) {
                                $('#'+items_id+' tr[data-id="'+result.data.id+'"] [data="'+list_fields[key].code+'"]').html('<span class="glyphicon glyphicon-'+list_fields[key].map[result.data[list_fields[key].code]].glyphicon+map_class+'" title="'+(list_fields[key].map[result.data[list_fields[key].code]]['title_'+this.app.settings.app_locale] || list_fields[key].map[result.data[list_fields[key].code]].title)+'"></span>');
                                $('#'+items_id_mob+' tr[data-id="'+result.data.id+'"] [data="'+list_fields[key].code+'"]').html('<span class="glyphicon glyphicon-'+list_fields[key].map[result.data[list_fields[key].code]].glyphicon+map_class+'" title="'+(list_fields[key].map[result.data[list_fields[key].code]]['title_'+this.app.settings.app_locale] || list_fields[key].map[result.data[list_fields[key].code]].title)+'"></span>');
                            }
                        }
                    }
                    if (view_fields !== undefined) {
                        $('#'+items_id+' tr[data-id="'+result.data.id+'"] [data="item-view"]').click({form: this}, this.rdbButtonClick).show();
                        $('#'+items_id_mob+' tr[data-id="'+result.data.id+'"] [data="item-view"]').click({form: this}, this.rdbButtonClick).show();
                    }

                    $('#' + items_id + ' tr[data-id="' + result.data.id + '"] [data="item-save-quick"]').click({form: this}, this.rdbButtonClick);
                    $('#' + items_id_mob + ' tr[data-id="' + result.data.id + '"] [data="item-save-quick"]').click({form: this}, this.rdbButtonClick);
                    $('#' + items_id + ' tr[data-id="' + result.data.id + '"] [data="item-cancel-quick"]').click({form: this}, this.rdbButtonClick);
                    $('#' + items_id_mob + ' tr[data-id="' + result.data.id + '"] [data="item-cancel-quick"]').click({form: this}, this.rdbButtonClick);
                    if (result.data.can_update) {
                        $('#' + items_id + ' tr[data-id="' + result.data.id + '"] [data="item-edit"]').click({form: this}, this.rdbButtonClick).show();
                        $('#' + items_id_mob + ' tr[data-id="' + result.data.id + '"] [data="item-edit"]').click({form: this}, this.rdbButtonClick).show();
                        $('#' + items_id + ' tr[data-id="' + result.data.id + '"] [data="item-edit-quick"]').click({form: this}, this.rdbButtonClick).show();
                        $('#' + items_id_mob + ' tr[data-id="' + result.data.id + '"] [data="item-edit-quick"]').click({form: this}, this.rdbButtonClick).show();
                    }
                    if (result.data.can_delete) {
                        $('#' + items_id + ' tr[data-id="' + result.data.id + '"] [data="item-delete"]').click({form: this}, this.rdbButtonClick).show();
                        $('#' + items_id_mob + ' tr[data-id="' + result.data.id + '"] [data="item-delete"]').click({form: this}, this.rdbButtonClick).show();
                    }
                } else if (result.status === 'error') {
                    this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                } else {
                    this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
        return false;
    }

    saveItem() {
        let html, html_mob, form, search_id, url, parent_form, parent_id, parent_type, data, options, control, key, map_class, items_id, items_id_mob, table;
        let block_tag, block_tag_suffix, res;
        parent_form = this.app.forms[this.parent_id];
        parent_id = this.parent_id;
        data = {};
        if (this.app.forms[parent_id] !== undefined) {
            parent_type = this.app.forms[parent_id].form_type;
        }
        if (parent_type === 'item-edit') {
            table = this.app.tables[parent_form.form.code][parent_form.item_id][this.parent_items_field_code];
            if (this.item_id === 'new') {
                for (key in this.quick_fields) {
                    if (this.quick_fields[key].master_id) {
                        data[this.quick_fields[key].code] = parent_form.item_id;
                    }    
                }    
            }    
        } else {
            if (this.app.tables[this.form.code] === undefined) {
                this.app.tables[this.form.code] = {};
            }
            table = this.app.tables[this.form.code];
        }    
        if (this.item_id === 'new') {
            url = this.app.api_base + this.urls.base 
        } else {
            url = this.app.api_base + this.urls.base+'/' + this.item_id;
        }
        for (key in this.edit_fields) {
            control = this.item.code+'_'+this.edit_fields[key].code+'_'+this.item_id+'_'+this.form_tag;
            if (this.edit_fields[key].type === 'multiselect') {
                options = [];
                $('#'+control+' option:selected').each(function() {
                    options.push($(this).val());
                });
                data[this.edit_fields[key].code] = options;
            } else if (this.edit_fields[key].type === 'block') {
                if (this.edit_fields[key].save_function !== undefined) {
                    data[this.edit_fields[key].code] = this.app.helpers[this.edit_fields[key].save_helper][this.edit_fields[key].save_function]({
                        form_id: this.form_id,
                        block_field: this.edit_fields[key],
                        block_code: this.edit_fields[key].block_code,
                        block_suffix: '',
                        field_prefix: '',
                        parent_block_tag_suffix: ''
                    });
                }
            } else if (this.edit_fields[key].type === 'blockarray') {
                if (this.edit_fields[key].save_function !== undefined) {
                    if (this.edit_fields[key].key_code !== undefined) {
                        data[this.edit_fields[key].code] = {};
                    } else {
                        data[this.edit_fields[key].code] = [];
                    }    
                    form = this;
                    $('#'+this.form_id+'_form .block-'+this.edit_fields[key].code.replace(new RegExp('_', 'g'), '-')+' > .block-edit').each(function() {
                        block_tag = $(this).attr('data-tag');
                        block_tag_suffix = '_'+block_tag;
                        if (this.edit_fields[key].key_code !== undefined) {
                            res = form.app.helpers[form.edit_fields[key].save_helper][form.edit_fields[key].save_function]({
                                form_id: form.form_id,
                                block_field: form.edit_fields[key],
                                block_code: form.edit_fields[key].block_code,
                                block_suffix: '',
                                field_prefix: '',
                                parent_block_tag_suffix: block_tag_suffix
                            });    
                            if (this.edit_fields[key].value_code !== undefined) {
                                data[form.edit_fields[key].code][res[this.edit_fields[key].key_code]] = res[this.edit_fields[key].value_code];
                            } else {
                                data[form.edit_fields[key].code][res[this.edit_fields[key].key_code]] = res;
                            }    
                        } else {
                            res = form.app.helpers[form.edit_fields[key].save_helper][form.edit_fields[key].save_function]({
                                form_id: form.form_id,
                                block_field: form.edit_fields[key],
                                block_code: form.edit_fields[key].block_code,
                                block_suffix: '',
                                field_prefix: '',
                                parent_block_tag_suffix: block_tag_suffix
                            });    
                            if (this.edit_fields[key].value_code !== undefined) {
                                data[form.edit_fields[key].code].push(res[this.edit_fields[key].value_code]);
                            } else {
                                data[form.edit_fields[key].code].push(res);
                            }    
                        }
                    });
                }
            } else if (this.edit_fields[key].type === 'checkbox') {
                if ($('#'+control).is(':checked')) {
                    data[this.edit_fields[key].code] = 1;
                } else {
                    data[this.edit_fields[key].code] = 0;
                }
            } else if (this.edit_fields[key].type === 'hidden') {
                data[this.edit_fields[key].code] = $('#'+control).val();
                if (this.edit_fields[key].master_id) {
                    if (this.item_id === 'new') {
                        if ((data[this.edit_fields[key].code] === undefined) || (data[this.edit_fields[key].code].length === 0)) {
                            if (parent_form !== undefined) {
                                data[this.edit_fields[key].code] = parent_form.item_id;
                            }
                        }
                        if ((data[this.edit_fields[key].code] === undefined) || (data[this.edit_fields[key].code].length === 0)) {
                            data[this.edit_fields[key].code] = this.master_id;
                        }
                    }
                }    
            } else if ((this.edit_fields[key].type === 'text') || (this.edit_fields[key].type === 'textarea') || (this.edit_fields[key].type === 'select') || (this.edit_fields[key].type === 'dependentselect')) {
                data[this.edit_fields[key].code] = $('#'+control).val();
            }
        }    
        $.ajax({
            url: url,
            type: "POST",
            data: JSON.stringify(data),
            contentType: "application/json; charset=utf-8",
            dataType: "json",
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
            },
            crossDomain: true,
            context: this,
            success: function(result) {
                if (result.status === 'ok') {
                    table[result.data.id] = result.data;
                    if (parent_form !== undefined) {
                        if (parent_type === 'item-list') {
                            items_id = this.parent_id + '_items';
                            items_id_mob = this.parent_id + '_items_mob';
                        } else if (parent_type === 'item-edit') {
                            items_id = parent_form.item.code + '_' + this.parent_items_field_code + '_items_' + parent_form.item_id + '_' + parent_form.form_tag;
                            items_id_mob = parent_form.item.code + '_' + this.parent_items_field_code + '_items_mob_' + parent_form.item_id + '_' + parent_form.form_tag;
                        }
                        if (this.item_id === 'new') {
                            this.item_id = result.data.id;
                            html = this.app.settings.templates[this.templates.item];
                            html = html.replace(new RegExp('#id#', 'g'), this.item_id);
                            $('#' + items_id).append(html);
                            html_mob = this.app.settings.templates[this.templates.item + '_mob'];
                            html_mob = html_mob.replace(new RegExp('#id#', 'g'), this.item_id);
                            $('#' + items_id_mob).append(html);
                            if (this.view_fields !== undefined) {
                                $('#' + items_id + ' tr[data-id="' + this.item_id + '"] [data="item-view"]').click({form: parent_form}, parent_form.rdbButtonClick).show();
                                $('#' + items_id_mob + ' tr[data-id="' + this.item_id + '"] [data="item-view"]').click({form: parent_form}, parent_form.rdbButtonClick).show();
                            }

                            $('#' + items_id + ' tr[data-id="' + this.item_id + '"] [data="item-save-quick"]').click({form: parent_form}, parent_form.rdbButtonClick);
                            $('#' + items_id_mob + ' tr[data-id="' + this.item_id + '"] [data="item-save-quick"]').click({form: parent_form}, parent_form.rdbButtonClick);
                            $('#' + items_id + ' tr[data-id="' + this.item_id + '"] [data="item-cancel-quick"]').click({form: parent_form}, parent_form.rdbButtonClick);
                            $('#' + items_id_mob + ' tr[data-id="' + this.item_id + '"] [data="item-cancel-quick"]').click({form: parent_form}, parent_form.rdbButtonClick);
                            if (result.data.can_update) {
                                $('#' + items_id + ' tr[data-id="' + this.item_id + '"] [data="item-edit"]').click({form: parent_form}, parent_form.rdbButtonClick).show();
                                $('#' + items_id_mob + ' tr[data-id="' + this.item_id + '"] [data="item-edit"]').click({form: parent_form}, parent_form.rdbButtonClick).show();
                                $('#' + items_id + ' tr[data-id="' + this.item_id + '"] [data="item-edit-quick"]').click({form: parent_form}, parent_form.rdbButtonClick).show();
                                $('#' + items_id_mob + ' tr[data-id="' + this.item_id + '"] [data="item-edit-quick"]').click({form: parent_form}, parent_form.rdbButtonClick).show();
                            }
                            if (result.data.can_delete) {
                                $('#' + items_id + ' tr[data-id="' + this.item_id + '"] [data="item-delete"]').click({form: parent_form}, parent_form.rdbButtonClick).show();
                                $('#' + items_id_mob + ' tr[data-id="' + this.item_id + '"] [data="item-delete"]').click({form: parent_form}, parent_form.rdbButtonClick).show();
                            }
                        }
                        for (key in this.list_fields) {
                            if ((this.list_fields[key].type === 'text') || (this.list_fields[key].type === 'textarea') || (this.list_fields[key].type === 'readonly')) {
                                if (this.list_fields[key].map !== undefined) {
                                    if (this.list_fields[key].map[this.app.tables[this.form.code][result.data.id][this.list_fields[key].code]] !== undefined) {
                                        $('#' + items_id + ' tr[data-id=' + this.item_id + '] [data="' + this.list_fields[key].code + '"]').html(this.list_fields[key].map[table[this.item_id][this.list_fields[key].code]].value);
                                        $('#' + items_id_mob + ' tr[data-id=' + this.item_id + '] [data="' + this.list_fields[key].code + '"]').html(this.list_fields[key].map[table[this.item_id][this.list_fields[key].code]].value);
                                    } else {
                                        $('#' + items_id + ' tr[data-id=' + this.item_id + '] [data="' + this.list_fields[key].code + '"]').html(this.list_fields[key].nomatch);
                                        $('#' + items_id_mob + ' tr[data-id=' + this.item_id + '] [data="' + this.list_fields[key].code + '"]').html(this.list_fields[key].nomatch);
                                    }
                                } else {
                                    $('#' + items_id + ' tr[data-id="' + this.item_id + '"] [data="' + this.list_fields[key].code + '"]').html(result.data[this.list_fields[key].code]);
                                    $('#' + items_id_mob + ' tr[data-id="' + this.item_id + '"] [data="' + this.list_fields[key].code + '"]').html(result.data[this.list_fields[key].code]);
                                }
                            }
                            if (this.list_fields[key].type === 'glyphicon') {
                                map_class = '';
                                if (this.list_fields[key].map[result.data[this.list_fields[key].code]].class !== undefined) {
                                    map_class = ' ' + this.list_fields[key].map[table[this.item_id][this.list_fields[key].code]].class;
                                }
                                if (this.list_fields[key].map[result.data[this.list_fields[key].code]] !== undefined) {
                                    $('#' + items_id + ' tr[data-id="' + this.item_id + '"] [data="' + this.list_fields[key].code + '"]').html('<span class="glyphicon glyphicon-' + this.list_fields[key].map[table[this.item_id][this.list_fields[key].code]].glyphicon + map_class + '" title="' + (this.list_fields[key].map[result.data[this.list_fields[key].code]]['title_' + this.app.settings.app_locale] || this.list_fields[key].map[table[this.item_id][this.list_fields[key].code]].title) + '"></span>');
                                    $('#' + items_id_mob + ' tr[data-id="' + this.item_id + '"] [data="' + this.list_fields[key].code + '"]').html('<span class="glyphicon glyphicon-' + this.list_fields[key].map[table[this.item_id][this.list_fields[key].code]].glyphicon + map_class + '" title="' + (this.list_fields[key].map[result.data[this.list_fields[key].code]]['title_' + this.app.settings.app_locale] || this.list_fields[key].map[table[this.item_id][this.list_fields[key].code]].title) + '"></span>');
                                }
                            }
                        }
                        this.closeForm();
                    } else {
                        location.reload();
                    }
                } else if (result.status === 'error') {
                    this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                } else {
                    this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                }
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
        return false;
    }

    saveItemQuick(item_id, items_form_code, items_field_code) {
        let data, key, control, code, map_class, items_id, items_id_mob, list_fields, view_fields, table, urls_base;
        if (this.form_type === 'item-list') {
            items_id = this.form_id+'_items';
            items_id_mob = this.form_id+'_items_mob';
            list_fields = this.list_fields;
            view_fields = this.view_fields;
            table = this.app.tables[this.form.code];
            urls_base = this.urls.base;
        } else if (this.form_type === 'item-edit') {
            items_id = this.item.code+'_'+items_field_code+'_items_'+this.item_id+'_'+this.form_tag;
            items_id_mob = this.item.code+'_'+items_field_code+'_items_mob_'+this.item_id+'_'+this.form_tag;
            list_fields = this.app.settings.forms[items_form_code].list_fields;
            view_fields = this.app.settings.forms[items_form_code].view_fields;
            table = this.app.tables[this.form.code][this.item_id][items_field_code];
            urls_base = this.app.settings.forms[items_form_code].urls.base;
        }
        data = {};
        for (key in list_fields) {
            if ((list_fields[key].type === 'text')||(list_fields[key].type === 'textarea')) {
                if (list_fields[key].type === 'text') {
                    control = 'input';
                }    
                if (list_fields[key].type === 'textarea') {
                    control = 'textarea';
                }    
                if (list_fields[key].edit_type === 'select') {
                    control = 'select';
                }    
                if (list_fields[key].edit_code !== undefined) {
                    code = list_fields[key].edit_code;
                } else {
                    code = list_fields[key].code;
                }
                if ($('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"] '+control).length) {
                    data[code] = $('#' + items_id + ' tr[data-id=' + item_id + '] [data="' + list_fields[key].code + '"] ' + control).val();
                } else {
                    data[code] = $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="' + list_fields[key].code + '"] ' + control).val();
                }
            }
        }    
        $.ajax({
            url: this.app.api_base + urls_base + '/' + item_id,
            type: "POST",
            data: JSON.stringify(data),
            contentType: "application/json; charset=utf-8",
            dataType: "json",
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            context: this,
            success: function(result){
                if (result.status === 'ok') {
                    table[item_id] = result.data;
                    for (key in list_fields) {
                        if ((list_fields[key].type === 'text')||(list_fields[key].type === 'textarea')||(list_fields[key].type === 'readonly')) {
                            if (list_fields[key].map !== undefined) {
                                if (list_fields[key].map[table[item_id][list_fields[key].code]] !== undefined) {
                                    $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].map[table[item_id][list_fields[key].code]].value);
                                    $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].map[table[item_id][list_fields[key].code]].value);
                                } else {
                                    $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].nomatch);
                                    $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].nomatch);
                                }
                            } else {
                                $('#'+items_id+' tr[data-id="'+item_id+'"] [data="'+list_fields[key].code+'"]').html(table[item_id][list_fields[key].code]);
                                $('#'+items_id_mob+' tr[data-id="'+item_id+'"] [data="'+list_fields[key].code+'"]').html(table[item_id][list_fields[key].code]);
                            }
                        }    
                        if (list_fields[key].type === 'glyphicon') {
                            map_class = '';
                            if (list_fields[key].map[table[item_id][list_fields[key].code]].class !== undefined ) {
                                map_class = ' '+list_fields[key].map[table[item_id][list_fields[key].code]].class;
                            }
                            if (list_fields[key].map[table[item_id][list_fields[key].code]] !== undefined) {
                                $('#'+items_id+' tr[data-id="'+item_id+'"] [data="'+list_fields[key].code+'"]').html('<span class="glyphicon glyphicon-'+list_fields[key].map[table[item_id][list_fields[key].code]].glyphicon+map_class+'" title="'+(list_fields[key].map[table[item_id][list_fields[key].code]]['title_'+this.app.settings.app_locale] || list_fields[key].map[table[item_id][list_fields[key].code]].title)+'"></span>');
                                $('#'+items_id_mob+' tr[data-id="'+item_id+'"] [data="'+list_fields[key].code+'"]').html('<span class="glyphicon glyphicon-'+list_fields[key].map[table[item_id][list_fields[key].code]].glyphicon+map_class+'" title="'+(list_fields[key].map[table[item_id][list_fields[key].code]]['title_'+this.app.settings.app_locale] || list_fields[key].map[table[item_id][list_fields[key].code]].title)+'"></span>');
                            }
                        }
                    }
                    if (view_fields !== undefined) {
                        $('#'+items_id+' tr[data-id="'+item_id+'"] [data="item-view"]').show();
                        $('#'+items_id_mob+' tr[data-id="'+item_id+'"] [data="item-view"]').show();
                    }

                    $('#' + items_id + ' tr[data-id=' + item_id + '] [data="item-save-quick"]').hide();
                    $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="item-save-quick"]').hide();
                    $('#' + items_id + ' tr[data-id=' + item_id + '] [data="item-cancel-quick"]').hide();
                    $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="item-cancel-quick"]').hide();
                    if (result.data.can_update) {
                        $('#' + items_id + ' tr[data-id=' + item_id + '] [data="item-edit-quick"]').show();
                        $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="item-edit-quick"]').show();
                        $('#' + items_id + ' tr[data-id=' + item_id + '] [data="item-edit"]').show();
                        $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="item-edit"]').show();
                    }
                    if (result.data.can_delete) {
                        $('#' + items_id + ' tr[data-id=' + item_id + '] [data="item-delete"]').show();
                        $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="item-delete"]').show();
                    }
                } else if (result.status === 'error') {
                    this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                } else {
                    this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
        return false;
    }

    rdbButtonClick(event) {
        let form, form_id, item_id, data, code, items_form_code, items_field_code, item_items, block_tag;
        form_id = $(this).closest('.rdb-form').attr('data-id');
        item_id = $(this).closest('tr').attr('data-id');
        if (item_id === undefined) {
            item_id = $(this).attr('data-item-id');
        }
        item_items = $(this).closest('.item-items');
        if (item_items !== undefined) {
            items_form_code = item_items.attr('data-form-code');
            items_field_code = item_items.attr('data-field-code');
        }    
        data = $(this).attr('data');
        code = $(this).attr('data-code');
        block_tag = $(this).closest('.block-edit').attr('data-tag');
        if (['item-edit', 'item-add', 'item-view'].indexOf(data) !== -1) {
            form = {};
            if (data === 'item-edit') {
                form.form_type = 'item-edit';
            }
            if (data === 'item-add') {
                form.form_type = 'item-new';
            }
            if (data === 'item-view') {
                form.form_type = 'item-view';
            }
            //for item-edit inside view form
            if (item_id === undefined) {
                item_id = event.data.form.item_id;
            }
            form.item_id = item_id;
            if (items_form_code !== undefined) {
                form.form_code = items_form_code;
                form.parent_items_field_code = items_field_code;
            } else {
                form.form_code = event.data.form.form.code;
            }    
            form.parent_id = form_id;
            event.data.form.app.showForm(form);
        } else if (data === 'form-page-prev') {
            event.data.form.prevPage();
        } else if (data === 'form-page-next') {
            event.data.form.nextPage();
        } else if (data === 'item-add-quick') {
            event.data.form.newItemQuick(items_form_code, items_field_code);
        } else if (data === 'form-search') {
            event.data.form.searchForm();
        } else if (['item-cancel', 'item-close', 'form-close'].indexOf(data) !== -1) {
            event.data.form.closeForm();
        } else if (data === 'item-delete') {
            event.data.form.deleteItem(item_id, items_form_code, items_field_code);
        } else if (data === 'item-edit-quick') {
            event.data.form.editItemQuick(item_id, items_form_code, items_field_code);
        } else if (data === 'item-save-quick') {
            event.data.form.saveItemQuick(item_id, items_form_code, items_field_code);
        } else if (data === 'item-cancel-quick') {
            event.data.form.cancelItemQuick(item_id, items_form_code, items_field_code);
        } else if (data === 'item-save') {
            event.data.form.saveItem();
        } else if (data === 'block-delete') {
            event.data.form.deleteBlock(block_tag);
        } else if (data === 'block-add') {
            event.data.form.addBlock(block_tag, event.data.params);
        } else if (data === 'block-add-first') {
            event.data.form.addBlock('first', event.data.params);
        } else if (data === 'search-create') {
            event.data.form.createSearchItem(code);
        } else if (data === 'search-search') {
            event.data.form.searchSearchItem(code);
        } else if (data === 'search-clear') {
            event.data.form.clearSearchItem(code);
        } else if (data === 'search-select') {
            event.data.form.selectSearchItem(code, item_id);
        } else if (data === 'item-action') {
            if (event.data.form.actions[code].type === 'form') {
                event.data.form.actionForm(code);
            }    
            if (event.data.form.actions[code].type === 'import') {
                event.data.form.actionImport(code);
            }
            if (event.data.form.actions[code].type === 'export') {
                event.data.form.actionExport(code);
            }
            if (event.data.form.actions[code].type === 'api') {
                event.data.form.actionApi(code);
            }
            if (event.data.form.actions[code].type === 'confirm_api') {
                event.data.form.actionConfirmApi(code);
            }
        }
        return false;
    }

    closeForm() {
        let parent_id, keys;
        parent_id = this.parent_id;
        $('#'+this.form_id+'_form').remove();
        delete this.app.forms[this.form_id];
        if (parent_id !== undefined) {
            this.app.showForm({ form_id: parent_id });
        } else {
            keys = Object.keys(this.app.forms);
            if (keys.length > 0) {
                this.app.showForm({ form_id: keys[keys.length - 1] });
            }
        }
    }

    closeNotificationError() {
        let parent_id, keys;
        parent_id = this.parent_id;
        $('#'+this.form_id+'_form').remove();
        delete this.app.forms[this.form_id];
        if (parent_id !== undefined) {
            this.app.showForm({ form_id: parent_id });
        } else {
            keys = Object.keys(this.app.forms);
            if (keys.length > 0) {
                this.app.showForm({ form_id: keys[keys.length - 1] });
            }
        }
    }

    actionForm(action_code) {
        let filter_field_values, key, key1, action;
        action = this.actions[action_code];
        filter_field_values = {};
        for (key in action.filter_fields) {
            if (action.filter_fields[key].type === 'select') {
                for (key1 in this.app.settings.forms[action.form_code].filter_fields) {
                    if (this.app.settings.forms[action.form_code].filter_fields[key1].code === action.filter_fields[key].code) {
                        filter_field_values[this.app.settings.forms[action.form_code].filter_fields[key1].code] = this.app.tables[this.form.code][this.item_id][action.filter_fields[key].source_code];
                    }
                    if (this.app.settings.forms[action.form_code].filter_fields[key1].code === action.filter_fields[key].dependent_code) {
                        filter_field_values[this.app.settings.forms[action.form_code].filter_fields[key1].code] = this.app.tables[this.form.code][this.item_id][action.filter_fields[key].dependent_source_code];
                    }
                    if (this.app.settings.forms[action.form_code].filter_fields[key1].code === action.filter_fields[key].dependent_code2) {
                        filter_field_values[this.app.settings.forms[action.form_code].filter_fields[key1].code] = this.app.tables[this.form.code][this.item_id][action.filter_fields[key].dependent_source_code2];
                    }
                    if (this.app.settings.forms[action.form_code].filter_fields[key1].code === action.filter_fields[key].dependent_code3) {
                        filter_field_values[this.app.settings.forms[action.form_code].filter_fields[key1].code] = this.app.tables[this.form.code][this.item_id][action.filter_fields[key].dependent_source_code3];
                    }
                }
            } else if ((action.filter_fields[key].type === 'text') || (action.filter_fields[key].type === 'readonly')) {
                for (key1 in this.app.settings.forms[action.form_code].filter_fields) {
                    if (this.app.settings.forms[action.form_code].filter_fields[key1].code === action.filter_fields[key].code) {
                        filter_field_values[this.app.settings.forms[action.form_code].filter_fields[key1].code] = this.app.tables[this.form.code][this.item_id][action.filter_fields[key].source_code];
                    }
                }
            }
        }
        this.app.showForm({ form_code: action.form_code, form_type: 'item-list', filter_field_values: filter_field_values });
    }    

    actionImport(action) {
        let item_id;
        item_id = $(this).closest('.item-view').attr('data-id');
        this.app.helpers['common'].rdbNotify(this.actions[action].title+' Request Sent', {className: 'info', autoHide: false});
    }

    actionExport(action) {
        let item_id;
        item_id = $(this).closest('.item-view').attr('data-id');
        this.app.helpers['common'].rdbNotify(this.actions[action].title+' Request Sent', {className: 'info', autoHide: false});
    }

    actionApi(action) {
        let item_id, form;
        item_id = $(this).closest('.item-view').attr('data-id');
        form = this;
        bootbox.confirm({
            title: 'Confirmation',
            message: 'Do you confirm ' + this.actions[action].title + ' ?',
            callback: function (result) {
                if (result) {
                    $.ajax({
                        url: form.app.api_base + form.urls.base + '/' + form.item_id + '/' + form.actions[action].api_function,
                        type: "POST",
                        data: {},
                        headers: {Accept: 'application/json'},
                        xhrFields: {
                            withCredentials: true
                        },
                        crossDomain: true,
                        context: form,
                        success: function (result) {
                            if (result.status === 'ok') {
                                this.app.helpers['common'].rdbNotify(form.actions[action].title + ' Request Sent', {className: 'info', autoHide: false});
                            } else if (result.status === 'error') {
                                this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                            } else {
                                this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                            }
                        },
                        error: function (xhr) {
                            if (xhr.status === 401) {
                                location.assign('https://' + location.host + '/relogin');
                            }
                        }
                    });
                }
            }
        });
    }

    actionConfirmApi(action) {
        let item_id, form;
        item_id = $(this).closest('.item-view').attr('data-id');
        form = this;
        bootbox.prompt({
            title: "Type '" + form.actions[action].confirm_string +"' to confirm",
            callback: function (result) {
                if (result == form.actions[action].confirm_string) {
                    $.ajax({
                        url: form.app.api_base + form.urls.base + '/' + form.item_id + '/' + form.actions[action].api_function,
                        type: "POST",
                        data: {},
                        headers: {Accept: 'application/json'},
                        xhrFields: {
                            withCredentials: true
                        },
                        crossDomain: true,
                        context: form,
                        success: function (result) {
                            if (result.status === 'ok') {
                                this.app.helpers['common'].rdbNotify(form.actions[action].title + ' Request Sent', {className: 'info', autoHide: false});
                                form.closeForm();
                            } else if (result.status === 'error') {
                                this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                            } else {
                                this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                            }
                        },
                        error: function (xhr) {
                            if (xhr.status === 401) {
                                location.assign('https://' + location.host + '/relogin');
                            }
                        }
                    });
                }
            }
        });
    }

    cancelItemQuick(item_id, items_form_code, items_field_code) {
        let key, map_class, items_id, items_id_mob, list_fields, view_fields, table;
        if (this.form_type === 'item-list') {
            items_id = this.form_id+'_items';
            items_id_mob = this.form_id+'_items_mob';
            list_fields = this.list_fields;
            view_fields = this.view_fields;
            table = this.app.tables[this.form.code];
        } else if (this.form_type === 'item-edit') {
            items_id = this.item.code+'_'+items_field_code+'_items_'+this.item_id+'_'+this.form_tag;
            items_id_mob = this.item.code+'_'+items_field_code+'_items_mob_'+this.item_id+'_'+this.form_tag;
            list_fields = this.app.settings.forms[items_form_code].list_fields;
            view_fields = this.app.settings.forms[items_form_code].view_fields;
            table = this.app.tables[this.form.code][this.item_id][items_field_code];
        }    
        for (key in list_fields) {
            if (list_fields[key].edit_type === 'select') {
                if (list_fields[key].map !== undefined) {
                    if (list_fields[key].map[table[item_id][list_fields[key].code]] !== undefined) {
                        $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].map[table[item_id][list_fields[key].code]].value);
                        $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].map[table[item_id][list_fields[key].code]].value);
                    } else {
                        $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].nomatch);
                        $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(list_fields[key].nomatch);
                    }
                } else {
                    $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(table[item_id][list_fields[key].code]);
                    $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(table[item_id][list_fields[key].code]);
                }
            } else if ((list_fields[key].type === 'text')||(list_fields[key].type === 'textarea')) {
                $('#'+items_id+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(table[item_id][list_fields[key].code]);
                $('#'+items_id_mob+' tr[data-id='+item_id+'] [data="'+list_fields[key].code+'"]').html(table[item_id][list_fields[key].code]);
            } else if (list_fields[key].type === 'glyphicon') {
                map_class = '';
                if (list_fields[key].map[table[item_id][list_fields[key].code]].class !== undefined ) {
                    map_class = ' '+list_fields[key].map[table[item_id][list_fields[key].code]].class;
                }
                if (list_fields[key].map[table[item_id][list_fields[key].code]] !== undefined) {
                    $('#'+items_id+' tr[data-id="'+item_id+'"] [data="'+list_fields[key].code+'"]').html('<span class="glyphicon glyphicon-'+list_fields[key].map[table[item_id][list_fields[key].code]].glyphicon+map_class+'" title="'+(list_fields[key].map[table[item_id][list_fields[key].code]]['title_'+this.app.settings.app_locale] || list_fields[key].map[table[item_id][list_fields[key].code]].title)+'"></span>');
                    $('#'+items_id_mob+' tr[data-id="'+item_id+'"] [data="'+list_fields[key].code+'"]').html('<span class="glyphicon glyphicon-'+list_fields[key].map[table[item_id][list_fields[key].code]].glyphicon+map_class+'" title="'+(list_fields[key].map[table[item_id][list_fields[key].code]]['title_'+this.app.settings.app_locale] || list_fields[key].map[table[item_id][list_fields[key].code]].title)+'"></span>');
                }
            }
        }
        if (view_fields !== undefined) {
            $('#'+items_id+' tr[data-id="'+item_id+'"] [data="item-view"]').show();
            $('#'+items_id_mob+' tr[data-id="'+item_id+'"] [data="item-view"]').show();
        }

        $('#' + items_id + ' tr[data-id=' + item_id + '] [data="item-save-quick"]').hide();
        $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="item-save-quick"]').hide();
        $('#' + items_id + ' tr[data-id=' + item_id + '] [data="item-cancel-quick"]').hide();
        $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="item-cancel-quick"]').hide();
        if (table[item_id]['can_update']) {
            $('#' + items_id + ' tr[data-id=' + item_id + '] [data="item-edit-quick"]').show();
            $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="item-edit-quick"]').show();
            $('#' + items_id + ' tr[data-id=' + item_id + '] [data="item-edit"]').show();
            $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="item-edit"]').show();
        }
        if (table[item_id]['can_delete']) {
            $('#' + items_id + ' tr[data-id=' + item_id + '] [data="item-delete"]').show();
            $('#' + items_id_mob + ' tr[data-id=' + item_id + '] [data="item-delete"]').show();
        }
        return false;
    }

    deleteItem(item_id, items_form_code, items_field_code) {
        let items_id, items_id_mob, list_fields, view_fields, table, urls_base, item_code, form;
        if (this.form_type === 'item-list') {
            items_id = this.form_id+'_items';
            items_id_mob = this.form_id+'_items_mob';
            list_fields = this.list_fields;
            view_fields = this.view_fields;
            table = this.app.tables[this.form.code];
            urls_base = this.urls.base;
            item_code = this.item.code;
        } else if (this.form_type === 'item-edit') {
            items_id = this.item.code+'_'+items_field_code+'_items_'+this.item_id+'_'+this.form_tag;
            items_id_mob = this.item.code+'_'+items_field_code+'_items_mob_'+this.item_id+'_'+this.form_tag;
            list_fields = this.app.settings.forms[items_form_code].list_fields;
            view_fields = this.app.settings.forms[items_form_code].view_fields;
            table = this.app.tables[this.form.code][this.item_id][items_field_code];
            urls_base = this.app.settings.forms[items_form_code].urls.base;
            item_code = this.app.settings.forms[items_form_code].item.code;
        }
        form = this;
        bootbox.confirm({
            title: 'Confirmation',
            message: 'Do you confirm '+item_code+' deletion?',
            callback: function (result) {
                if (result) {
                    $.ajax({
                        url: form.app.api_base + urls_base + '/' + item_id,
                        type: "DELETE",
                        data: {},
                        headers: {Accept: 'application/json'},
                        xhrFields: {
                            withCredentials: true
                        },
                        crossDomain: true,
                        context: form,
                        success: function (result) {
                            if (result.status === 'ok') {
                                $('#' + items_id + ' tr[data-id="' + item_id + '"]').remove();
                            } else if (result.status === 'error') {
                                form.app.helpers['common'].rdbNotify(result.error, {
                                    className: 'error',
                                    autoHide: false
                                });
                            } else {
                                form.app.helpers['common'].rdbNotify('Internal Server Error!', {
                                    className: 'error',
                                    autoHide: false
                                });
                            }
                        },
                        error: function (xhr) {
                            if (xhr.status === 401) {
                                location.assign('https://' + location.host + '/relogin');
                            }
                        }
                    });
                }
            }
        });
    }

    createSearchItem(field_code) {
        let key, field;
        field = this.edit_fields[field_code];
        $.ajax({
            url: this.app.api_base + this.urls.base+'/' + this.item_id + '/'+field.create.code,
            type: "POST",
            data: {
            },
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            success: function(result){
                if (result.status === 'ok') {
                    $('#'+this.item.code+'_'+field.code+'_'+this.item_id).val(result.data.id);
                    for (key in field.list_fields) {
                        $('#'+this.item.code+'_'+field.relation+'_'+field.list_fields[key].code+'_'+this.item_id).val(result.data[field.list_fields[key].code]);
                    }
                    this.refreshListItem();
                } else if (result.status === 'error') {
                    this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                } else {
                    this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });

    }    

    searchSearchItem(field_code) {
        let key, lkey, html, field, data;
        field = this.edit_fields[field_code];
        data = {};
        for (key in this.app.settings.forms[field.form_code].filter_fields) {
            if ((this.app.settings.forms[field.form_code].filter_fields[key].type === 'text')||(this.app.settings.forms[field.form_code].filter_fields[key].type === 'textarea')) {
                data[this.app.settings.forms[field.form_code].filter_fields[key].code] = $('#f_'+this.item.code+'_'+field.relation+'_'+this.app.settings.forms[field.form_code].filter_fields[key].code+'_'+this.item_id+'_'+this.form_tag).val();
            }
            /*
            if (field.filter_fields[key].type == 'constant') {
                data[this.app.settings.forms[field.form_code].filter_fields[key].code] = field.filter_fields[key].value;
            }
            if (field.filter_fields[key].type == 'field') {
                data[this.app.settings.forms[field.form_code].filter_fields[key].code] = $('#'+field.filter_fields[key].control+'_'+item_id).val();
            }
            */
        }
        $.ajax({
            url: this.app.api_base + this.app.settings.forms[field.form_code].urls.base,
            type: "GET",
            data: data,
            headers: this.app.getHeaders(),
            xhrFields: {
                withCredentials: true
             },
            crossDomain: true,
            context: this,
            success: function(result){
                if (result.status === 'ok') {
                    $('#'+this.item.code+'_'+field.relation+'_items_'+this.item_id+'_'+this.form_tag).html('');
                    for (key in result.data) {
                        html = this.app.settings.templates[this.app.settings.forms[field.form_code].templates.item];
                        html = html.replace(new RegExp('#id#', 'g'), result.data[key].id);
                        $('#'+this.item.code+'_'+field.relation+'_items_'+this.item_id+'_'+this.form_tag).append(html);
                        for (lkey in this.app.settings.forms[field.form_code].list_fields) {
                            if ((this.app.settings.forms[field.form_code].list_fields[lkey].type === 'text')||(this.app.settings.forms[field.form_code].list_fields[lkey].type === 'textarea')) {
                                $('#'+this.item.code+'_'+field.relation+'_items_'+this.item_id+'_'+this.form_tag+' tr[data-id="'+result.data[key].id+'"] [data="'+this.app.settings.forms[field.form_code].list_fields[lkey].code+'"]').html(result.data[key][this.app.settings.forms[field.form_code].list_fields[lkey].code]);
                            }                            
                        }
                        $('#'+this.item.code+'_'+field.relation+'_items_'+this.item_id+'_'+this.form_tag+' tr[data-id="'+result.data[key].id+'"] [data="search-select"]').attr('data-code', field.code).click({form: this}, this.rdbButtonClick).show();
                    }    
                } else if (result.status === 'error') {
                    this.app.helpers['common'].rdbNotify(result.error, {className: 'error', autoHide: false});
                } else {
                    this.app.helpers['common'].rdbNotify('Internal Server Error!', {className: 'error', autoHide: false});
                }    
            },
            error: function(xhr){
                if (xhr.status === 401) {
                    location.assign('https://'+location.host+'/relogin');
                }
            }
        });   
    }

    clearSearchItem(field_code) {
        let key, field;
        field = this.edit_fields[field_code];
        $('#'+this.item.code+'_'+field.code+'_'+this.item_id+'_'+this.form_tag).val(null);
        for (key in this.app.settings.forms[field.form_code].list_fields) {
            $('#'+this.item.code+'_'+field.relation+'_'+this.app.settings.forms[field.form_code].list_fields[key].code+'_'+this.item_id+'_'+this.form_tag).val(null);
        }    
    }

    selectSearchItem(field_code, search_id) {
        let key, field;
        field = this.edit_fields[field_code];
        $('#'+this.item.code+'_'+field.code+'_'+this.item_id+'_'+this.form_tag).val(search_id);
        for (key in this.app.settings.forms[field.form_code].list_fields) {
            $('#'+this.item.code+'_'+field.relation+'_'+this.app.settings.forms[field.form_code].list_fields[key].code+'_'+this.item_id+'_'+this.form_tag).val($('#'+this.item.code+'_'+field.relation+'_items_'+this.item_id+'_'+this.form_tag+' tr[data-id="'+search_id+'"] [data="'+this.app.settings.forms[field.form_code].list_fields[key].code+'"]').html());
        }    
        $('#'+this.item.code+'_'+field.relation+'_select_'+this.item_id+'_'+this.form_tag).collapse('hide');
        return false;
    }

    deleteBlock(block_tag) {
        bootbox.confirm({
            title: 'Confirmation',
            message: 'Do you confirm block deletion?',
            callback: function (result) {
                if (result) {
                    $('.block-edit[data-tag="' + block_tag + '"]').remove();
                }
            }
        });
    }

    addBlock(block_tag, params) {
        params.after_block_tag = block_tag;
        this.app.helpers[params.block_field.new_helper][params.block_field.new_function](params);
    }

    prevPage() {
        this.form_page--;
        this.listForm();
        return false;
    }

    nextPage() {
        this.form_page++;
        this.listForm();
        return false;
    }

}   