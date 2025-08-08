<div class="panel panel-default item-edit" data-id="" data-tag="">
    <div class="panel-heading">
        {{ trans('forms.object_details', ['object' => $form['item']['title_' . env('APP_LOCALE')] ?? $form['item']['title']]) }}
    </div>
    <div class="panel-body">
        <div class="row">
            @foreach ($form['edit_fields'] as $edit_field)
                @if (!isset($edit_field['update_only']))
                    @if (($edit_field['type'] == 'select')||($edit_field['type'] == 'dependentselect'))
                        <div class="col-sm-3 col-xs-12">
                            <div class="form-group">
                                <label for="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#">
                                    {{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}
                                    @if (isset($edit_field['info']))
                                        <a href="#" class="rdb-button" data="side-info-show">
                                            <span class="glyphicon glyphicon-info-sign"></span>
                                        </a>
                                    @endif
                                </label>
                                <select id="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#" class="form-control input-sm">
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
                        <div class="col-sm-3 col-xs-12">
                            <div class="form-group">
                                <label for="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                                <select id="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#" class="form-control input-sm selectpicker" multiple>
                                </select>
                            </div>
                        </div>
                    @endif
                    @if ($edit_field['type'] == 'text')
                        <div class="col-sm-3 col-xs-12">
                            <div class="form-group">
                                <label for="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#">
                                    {{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}
                                    @if (isset($edit_field['info']))
                                        <a href="#" class="rdb-button" data="side-info-show">
                                            <span class="glyphicon glyphicon-info-sign"></span>
                                        </a>
                                    @endif
                                </label>
                                <input type="text" id="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#" value="" class="form-control input-sm">
                            </div>
                        </div>
                    @endif
                    @if ($edit_field['type'] == 'hidden')
                        <input type="hidden" id="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#" value="">
                    @endif
                    @if ($edit_field['type'] == 'readonly')
                        <div class="col-sm-3 col-xs-12 edit-form-only">
                            <div class="form-group">
                                <label for="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                                <div id="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#" class="form-control input-sm"></div>
                            </div>
                        </div>
                    @endif
                    @if ($edit_field['type'] == 'checkbox')
                        <div class="col-sm-3 col-xs-12">
                            <div class="form-group">
                                <label for="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                                <div class="input-sm checkbox-input">
                                    <input type="checkbox" id="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#" class="form-check-input" value="1">
                                </div>
                            </div>
                        </div>
                    @endif
                @endif
            @endforeach
        </div>    
        @foreach ($form['edit_fields'] as $edit_field)
            @if (!isset($edit_field['update_only']))
                @if (in_array($edit_field['type'], ['textarea', 'json', 'object']))
                    <div class="row">
                        <div class="col-sm-12 col-xs-12">
                            <div class="form-group">
                                <label for="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#">{{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}</label>
                                <textarea id="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#" class="form-control input-sm"></textarea>
                            </div>
                        </div>
                    </div>
                @endif
            @endif
        @endforeach
        @foreach ($form['edit_fields'] as $block_field)
            @if (!isset($block_field['update_only']))
                @if (($block_field['type'] == 'block') || ($block_field['type'] == 'blockarray'))
                    <div class="row">
                        <div class="col-sm-12 col-xs-12">
                            <div class="form-group">
                                <label>{{ $block_field['title_' . env('APP_LOCALE')] ?? $block_field['title'] }}</label>
                                @if ($block_field['type'] == 'blockarray')
                                    <a href="#" class="block-add-first-{{ str_replace('_', '-', $block_field['code']) }}" data="block-add-first" title="{{ trans('forms.add_as_first') }}">
                                        <span class="glyphicon glyphicon-plus"></span>
                                    </a>
                                @endif
                                <table class="table table-bordered">
                                    <tbody class="block-{{ str_replace('_', '-', $block_field['code']) }}">
                                    </tbody>
                                </table>
                            </div>
                        </div>
                    </div>
                @endif
            @endif
        @endforeach
    </div>
</div>
@foreach ($form['edit_fields'] as $edit_field)
    @if ($edit_field['type'] == 'search')
        <div class="panel panel-default item-edit" data-id="">
            <div class="panel-heading">
                {{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}
            </div>
            <div class="panel-body">
                <div class="row">
                    <input type="hidden" id="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_#id#_#tag#">
                    @foreach ($forms[$edit_field['form_code']]['filter_fields'] as $edit_filter_field)
                        @if ($edit_filter_field['type'] == 'text')
                            <div class="col-sm-3 col-xs-12">
                                <div class="form-group">
                                    <label for="{{ $form['item']['code'] }}_{{ $edit_field['relation'] }}_{{ $edit_filter_field['code'] }}_#id#_#tag#">{{ $edit_filter_field['title_' . env('APP_LOCALE')] ?? $edit_filter_field['title'] }}</label>
                                    <input type="text" id="{{ $form['item']['code'] }}_{{ $edit_field['relation'] }}_{{ $edit_filter_field['code'] }}_#id#_#tag#" class="form-control input-sm" value="" readonly>
                                </div>
                            </div>
                        @endif
                    @endforeach
                </div>
                <div class="row">
                    <div class="col-sm-12 col-xs-12">
                        <div class="form-group">
                            <input type="button" class="btn btn-primary btn-sm rdb-button" data="search-show" data-code="{{ $edit_field['code'] }}" data-toggle="collapse" data-target="#{{ $form['item']['code'] }}_{{ $edit_field['relation'] }}_select_#id#_#tag#" value="{{ trans('forms.select') }}">
                            @if (isset($edit_field['create']))
                            <input type="button" class="btn btn-primary btn-sm rdb-button" data="search-create" data-code="{{ $edit_field['code'] }}" value="{{ $edit_field['create']['title'] }}">
                            @endif
                            <input type="button" class="btn btn-primary btn-sm rdb-button" data="search-clear" data-code="{{ $edit_field['code'] }}" value="{{ trans('forms.clear') }}">
                        </div>
                    </div>            
                </div>
            </div>
        </div>
                
        <div class="panel panel-default item-edit collapse" data-id="" id="{{ $form['item']['code'] }}_{{ $edit_field['relation'] }}_select_#id#_#tag#">
        <div class="panel-heading">
            {{ trans('forms.search') }} {{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}
            </div>
            <div class="panel-body">
                <div class="row">
                    @foreach ($forms[$edit_field['form_code']]['filter_fields'] as $edit_filter_field)
                        @if ($edit_filter_field['type'] == 'text')
                            <div class="col-sm-3 col-xs-12">
                                <div class="form-group">
                                    <label for="f_{{ $form['item']['code'] }}_{{ $edit_field['relation'] }}_{{ $edit_filter_field['code'] }}_#id#_#tag#">{{ $edit_filter_field['title_' . env('APP_LOCALE')] ?? $edit_filter_field['title'] }}</label>
                                    <input type="text" id="f_{{ $form['item']['code'] }}_{{ $edit_field['relation'] }}_{{ $edit_filter_field['code'] }}_#id#_#tag#" class="form-control input-sm" value="">
                                </div>
                            </div>
                        @endif
                    @endforeach
                </div>
                <div class="row">
                    <div class="col-sm-12 col-xs-12">
                        <div class="form-group">
                            <input type="button" class="btn btn-primary btn-sm rdb-button" data="search-search" data-code="{{ $edit_field['code'] }}" value="{{ trans('forms.search') }}">
                        </div>
                    </div>            
                </div>
                <div class="row" style="margin-bottom:-15px;">
                    <table class="table table-striped tablesorter">
                        <thead>
                            <tr>
                                @foreach ($forms[$edit_field['form_code']]['list_fields'] as $edit_list_field)
                                    @if ($edit_list_field['type'] == 'text')
                                        <th>{{ $edit_list_field['title_' . env('APP_LOCALE')] ?? $edit_list_field['title'] }}</th>
                                    @endif
                                @endforeach
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody id="{{ $form['item']['code'] }}_{{ $edit_field['relation'] }}_items_#id#_#tag#">
                        </tbody>
                    </table>
                </div>
            </div>
        </div>
    @endif
@endforeach
@foreach ($form['edit_fields'] as $edit_field)
    @if ($edit_field['type'] == 'items')
        <div class="panel panel-default item-edit item-items" data-id="" data-form-code="{{ $edit_field['form_code'] }}" data-field-code="{{ $edit_field['code'] }}">
            <div class="panel-heading">
                {{ $edit_field['title_' . env('APP_LOCALE')] ?? $edit_field['title'] }}
                <div class="pull-right">
                    <a href="#" class="btn btn-info btn-xs rdb-button" data="item-add" title="Add {{ $edit_field['title'] }}">
                        <span class="glyphicon glyphicon-plus"></span> {{ trans('forms.add') }}
                    </a>
                    <a href="#" class="btn btn-info btn-xs rdb-button" data="item-add-quick" title="Quick Add {{ $edit_field['title'] }}">
                        <span class="glyphicon glyphicon-plus"></span> {{ trans('forms.quick_add') }}
                    </a>
                </div>
            </div>
            <div class="panel-body">
                <div class="row" style="margin-top:-15px;margin-bottom:-15px;">
                    <table class="table table-striped tablesorter">
                        <thead>
                            <tr>
                                @foreach ($forms[$edit_field['form_code']]['list_fields'] as $edit_list_field)
                                    @if ($edit_list_field['type'] == 'text')
                                        <th>{{ $edit_list_field['title_' . env('APP_LOCALE')] ?? $edit_list_field['title'] }}</th>
                                    @endif
                                @endforeach
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody id="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_items_#id#_#tag#">
                        </tbody>
                        <tfoot id="{{ $form['item']['code'] }}_{{ $edit_field['code'] }}_foot_#id#_#tag#">
                        </tfoot>
                    </table>
                </div>
            </div>
        </div>
    @endif
@endforeach
        
<div class="panel panel-default item-edit" data-id="">
    <div class="panel-body">
        <div class="row">
            <div class="col-sm-12 col-xs-12">
                <div class="form-group">
                    <input type="button" class="btn btn-primary btn-sm rdb-button" data="item-save" value="{{ trans('forms.save') }}">
                    <input type="button" class="btn btn-primary btn-sm rdb-button" data="item-cancel" value="{{ trans('forms.cancel') }}">
                </div>
            </div>            
        </div>
    </div>
</div>

