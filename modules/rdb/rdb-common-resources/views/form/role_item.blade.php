                                <tr data-item-id="#item_id#">
                                    <td style="width:300px;">
                                        &raquo; #item_name#
                                        <span class="glyphicon glyphicon-ok glyphicon-green check-role-item" title="Check All" style="cursor:pointer;"></span>
                                        <span class="glyphicon glyphicon-remove  glyphicon-red uncheck-role-item" title="Uncheck All" style="cursor:pointer;"></span>
                                    </td>
                                    <td style="width:100px;">
                                        #item_url#
                                    </td>
                                    <td style="width:80px;">
                                        <label class="btn btn-default btn-xs">
                                        <span class="text-success"><strong>{{ trans('forms.create') }} </strong></span>
                                            <input type="checkbox" class="permission-checkbox permission-create" value="#create_permission_code#" #create_checked#>
                                        </label>
                                    </td>
                                    <td style="width:80px;">
                                        <label class="btn btn-default btn-xs">
                                        <strong>{{ trans('forms.read') }} </strong>
                                        <input type="checkbox" class="permission-checkbox permission-read" value="#read_permission_code#" #read_checked#>
                                        </label>
                                    </td>
                                    <td style="width:80px;">
                                        <label class="btn btn-default btn-xs">
                                        <span class="text-warning"><strong>{{ trans('forms.update') }} </strong></span>
                                            <input type="checkbox" class="permission-checkbox permission-update" value="#update_permission_code#" #update_checked#>
                                            </label>
                                    </td>
                                    <td style="width:80px !important;">
                                        <label class="btn btn-default btn-xs">
                                        <span class="text-danger"><strong>{{ trans('forms.delete') }} </strong></span>
                                        <input type="checkbox" class="permission-checkbox permission-delete" value="#delete_permission_code#" #delete_checked#>
                                        </label>
                                    </td>
                                    <td style="width:80px !important;">
                                        <label class="btn btn-default btn-xs">
                                        <strong>{{ trans('forms.show') }} </strong>
                                        <input type="checkbox" class="permission-checkbox permission-show" value="#show_permission_code#" #show_checked#>
                                        </label>
                                    </td>
                                    <td style="width:80px !important;">
                                        <label class="btn btn-default btn-xs">
                                            <strong>{{ trans('forms.execute') }} </strong>
                                            <input type="checkbox" class="permission-checkbox permission-execute" value="#execute_permission_code#" #execute_checked#>
                                        </label>
                                    </td>
                                </tr>
