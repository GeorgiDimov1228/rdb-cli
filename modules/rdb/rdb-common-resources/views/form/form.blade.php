@if (!empty($form['filter_fields']))
<div class="panel panel-default item-list" data-tag="">
    <div class="panel-heading">
        {{ trans('forms.filter') }}
    </div>
    <div class="panel-body">
        <div class="row">
            @foreach ($form['filter_fields'] as $filter_field)
                @if (($filter_field['type'] == 'select')||($filter_field['type'] == 'dependentselect'))
                    <div class="col-sm-3 col-xs-12">
                        <div class="form-group">
                            <label for="f_{{ $form['item']['code'] }}_{{ $filter_field['code'] }}_#tag#">{{ $filter_field['title_' . env('APP_LOCALE')] ?? $filter_field['title'] }}</label>
                            <select id="f_{{ $form['item']['code'] }}_{{ $filter_field['code'] }}_#tag#" class="form-control input-sm">
                            @if (isset($filter_field['map']))
                                @foreach ($filter_field['map'] as $key => $item)
                                    <option value="{{ $key }}">{{ $item['value'] }}</option>
                                @endforeach
                            @endif
                            </select>
                        </div>
                    </div>
                @endif
                @if (($filter_field['type'] == 'text')||($filter_field['type'] == 'readonly'))
                    <div class="col-sm-3 col-xs-12">
                        <div class="form-group">
                            <label for="f_{{ $form['item']['code'] }}_{{ $filter_field['code'] }}_#tag#">{{ $filter_field['title_' . env('APP_LOCALE')] ?? $filter_field['title'] }}</label>
                            <input type="text" id="f_{{ $form['item']['code'] }}_{{ $filter_field['code'] }}_#tag#" class="form-control input-sm" value="">
                        </div>
                    </div>
                @endif
                @if ($filter_field['type'] == 'group')
                    <div class="col-sm-3 col-xs-12">
                        <div class="form-group">
                            <label>{{ $filter_field['title_' . env('APP_LOCALE')] ?? $filter_field['title'] }}</label>
                            <div class="input-sm checkbox-input">
                                @foreach ($form['filter_fields'] as $group_filter_field)
                                    @if (isset($group_filter_field['group']))
                                        @if ($group_filter_field['group'] == $filter_field['code'])
                                            <input type="checkbox" id="f_{{ $form['item']['code'] }}_{{ $group_filter_field['code'] }}_#tag#" class="form-check-input" value="1">
                                            <span class="glyphicon glyphicon-{{ $group_filter_field['glyphicon'] }} {{ $group_filter_field['class'] }}" title="{{ $group_filter_field['title_' . env('APP_LOCALE')] ?? $group_filter_field['title'] }}"></span>
                                            &nbsp;&nbsp;&nbsp;
                                        @endif
                                    @endif
                                @endforeach
                            </div>
                        </div>
                    </div>
                @endif
                @if ($filter_field['type'] == 'import')
                    <div class="col-sm-3 col-xs-12">
                        <div class="form-group">
                            <label for="f_{{ $form['item']['code'] }}_{{ $filter_field['code'] }}_#tag#">{{ $filter_field['title_' . env('APP_LOCALE')] ?? $filter_field['title'] }}</label>
                            <input type="file" id="f_{{ $form['item']['code'] }}_{{ $filter_field['code'] }}_#tag#" class="form-control input-sm" value="">
                        </div>
                    </div>
                @endif
            @endforeach
        </div>
        <div class="row">
        <div class="col-sm-12 col-xs-12">
                <div class="form-group">
                    <input type="button" class="btn btn-primary btn-sm rdb-button" data="form-search" value="{{ trans('forms.search') }}">
                    <input type="button" class="btn btn-primary btn-sm rdb-button" data="form-close" value="{{ trans('forms.close') }}">
                </div>
            </div>
        </div>
    </div>    
    
</div>
@endif

<div class="panel panel-default form-list" data-tag="">
    <div class="panel-heading">
        {{ $form['form']['title_' . env('APP_LOCALE')] ?? $form['form']['title'] }}
        <div class="pull-right">
            @if (!isset($form['form']['add']) || $form['form']['add'])
                <a href="#" class="btn btn-info btn-xs rdb-button" data="item-add" title="Add {{ $form['item']['title'] }}" style="display: none">
                    <span class="glyphicon glyphicon-plus"></span> {{ trans('forms.add') }}
                </a>
            @endif
            @if (!isset($form['form']['add_quick']) || $form['form']['add_quick'])
                <a href="#" class="btn btn-info btn-xs rdb-button" data="item-add-quick" title="Quick Add {{ $form['item']['title'] }}" style="display: none">
                    <span class="glyphicon glyphicon-plus"></span> {{ trans('forms.quick_add') }}
                </a>
            @endif
            @if (isset($form['form']['close_icon']) && $form['form']['close_icon'])
                <a href="#" class="btn btn-info btn-xs rdb-button" data="form-close" title="Close {{ $form['form']['title'] }}">
                    <span class="glyphicon glyphicon-remove"></span> {{ trans('forms.close') }}
                </a>
            @endif
        </div>
    </div>
    <div class="panel-body">
        @if (false)
        <div class="row">
            <ul class="pager">
                {{ trans('forms.records') }} <span class="form-page-from"></span> {{ trans('forms.to') }} <span class="form-page-to"></span> {{ trans('forms.of_total') }} <span class="form-total"></span>
                <!--(Page <span class="form-page"></span> from <span class="form-totalpage"></span>)&nbsp;-->
                <li class="rdb-button" data="form-page-prev"><a href="#">{{ trans('forms.previous_page') }}</a></li>
                <li class="rdb-button" data="form-page-next"><a href="#">{{ trans('forms.next_page') }}</a></li>
            </ul>
        </div>
        @endif
        <div class="row" style="margin-top:-15px;">
            <table class="table table-striped tablesorter classic-main-table">
                <thead>
                <tr>
                    @foreach ($form['list_fields'] as $list_field)
                        <th>{{ $list_field['title_' . env('APP_LOCALE')] ?? $list_field['title'] }}</th>
                    @endforeach
                    <th>{{ trans('forms.actions') }}</th>
                </tr>
                </thead>
                <tbody id="{{ $form['form']['code'] }}_#tag#_items">
                </tbody>
            </table>
            <table class="table table-striped tablesorter mobile-table">
                <tbody id="{{ $form['form']['code'] }}_#tag#_items_mob">
                </tbody>
            </table>
        </div>
        <div class="row" style="margin-bottom:-15px;">
            <ul class="pager">
            {{ trans('forms.records') }} <span class="form-page-from"></span> {{ trans('forms.to') }} <span class="form-page-to"></span> {{ trans('forms.of_total') }} <span class="form-total"></span>
                <!--(Page <span class="form-page"></span> from <span class="form-totalpage"></span>)&nbsp;-->
                <li class="rdb-button" data="form-page-prev"><a href="#">{{ trans('forms.previous_page') }}</a></li>
                <li class="rdb-button" data="form-page-next"><a href="#">{{ trans('forms.next_page') }}</a></li>
            </ul>
        </div>
    </div>
</div>
