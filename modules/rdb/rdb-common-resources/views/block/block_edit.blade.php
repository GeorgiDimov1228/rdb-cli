<tr class="block-edit" data-tag="#block_tag#">
    <td>
        <div class="row">
            @foreach ($block['edit_fields'] as $edit_field)
                @if (($edit_field['type'] == 'select') || ($edit_field['type'] == 'dependentselect'))
                    <div class="col-sm-3 col-xs-6">
                        <div class="form-group">
                            <label for="#field_id#_{{ $edit_field['code'] }}">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                            <select id="#field_id#_{{ $edit_field['code'] }}" class="form-control input-sm">
                            @if (isset($edit_field['map']))
                                @foreach ($edit_field['map'] as $key => $item)
                                    <option value="{{ $key }}">{{ $item['value'] }}</option>
                                @endforeach
                            @endif
                            </select>
                        </div>
                    </div>
                @endif
                @if ($edit_field['type'] == 'multiselect')
                    <div class="col-sm-3 col-xs-6">
                        <div class="form-group">
                            <label for="#field_id#_{{ $edit_field['code'] }}">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                            <select id="#field_id#_{{ $edit_field['code'] }}" class="form-control input-sm selectpicker" multiple>
                            </select>
                        </div>    
                    </div>   
                @endif
                @if ($edit_field['type'] == 'text')
                    <div class="col-sm-3 col-xs-6">
                        <div class="form-group">
                            <label for="#field_id#_{{ $edit_field['code'] }}">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                            <input type="text" id="#field_id#_{{ $edit_field['code'] }}" value="" class="form-control input-sm">
                        </div>    
                    </div>   
                @endif
                @if ($edit_field['type'] == 'readonly')
                    <div class="col-sm-3 col-xs-6 edit-form-only">
                        <div class="form-group">
                            <label for="#field_id#_{{ $edit_field['code'] }}">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                            <div id="#field_id#_{{ $edit_field['code'] }}" class="form-control input-sm"></div>
                        </div>    
                    </div>   
                @endif
                @if ($edit_field['type'] == 'checkbox')
                    <div class="col-sm-3 col-xs-6">
                        <div class="form-group">
                            <label for="#field_id#_{{ $edit_field['code'] }}">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                            <div class="input-sm">
                                <input type="checkbox" id="#field_id#_{{ $edit_field['code'] }}" class="form-check-input" value="1">
                            </div>
                        </div>
                    </div>
                @endif
            @endforeach
        </div>    
        @foreach ($block['edit_fields'] as $edit_field)
            @if ($edit_field['type'] == 'textarea')
                <div class="row">
                    <div class="col-sm-12 col-xs-12">
                        <div class="form-group">
                            <label for="#field_id#_{{ $edit_field['code'] }}">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                            <textarea id="#field_id#_{{ $edit_field['code'] }}" class="form-control input-sm"></textarea>
                        </div>    
                    </div>
                </div>
            @endif
        @endforeach
        @foreach ($block['edit_fields'] as $edit_field)
            @if ($edit_field['type'] == 'json')
                <div class="row edit-form-only">
                    <div class="col-sm-12 col-xs-12">
                        <div class="form-group">
                            <label for="#field_id#_{{ $edit_field['code'] }}">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                            <div id="#field_id#_{{ $edit_field['code'] }}"><pre></pre></div>
                        </div>    
                    </div>
                </div>
            @endif
        @endforeach
        @foreach ($block['edit_fields'] as $block_field)
            @if (($block_field['type'] == 'block') || ($block_field['type'] == 'blockarray'))
                <div class="row">
                    <div class="col-sm-12 col-xs-12">
                        <div class="form-group">
                            <label>{{ $block_field['title_' . env('APP_LOCALE')] ?? $block_field['title'] }}</label>
                            @if ($block_field['type'] == 'blockarray')
                                <a href="#" class="block-add-first-#field_prefix#-{{ str_replace('_', '-', $block_field['code']) }}#blog_tag_suffix#" data="block-add-first" title="{{ trans('forms.add_as_first') }}">
                                    <span class="glyphicon glyphicon-plus"></span>
                                </a>    
                            @endif    
                            <table class="table table-bordered">
                                <tbody class="block-#field_prefix#-{{ str_replace('_', '-', $block_field['code']) }}#blog_tag_suffix#">
                                </tbody>
                            </table> 
                        </div>
                    </div>
                </div>
            @endif
        @endforeach
        @if ($block['type'] == 'blockarray')
            <div class="row">
                <div class="col-sm-12 col-xs-12">
                    <div class="form-group">
                        <a href="#" class="rdb-button" data="block-delete" title="{{ trans('forms.delete') }}">
                            <span class="glyphicon glyphicon-trash"></span>
                        </a>
                        <a href="#" class="rdb-button" data="block-add" title="{{ trans('forms.add') }}">
                            <span class="glyphicon glyphicon-plus"></span>
                        </a>
                    </div>
                </div>            
            </div>
        @endif
    </td>    
</tr>