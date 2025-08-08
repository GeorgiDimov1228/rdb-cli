<div class="panel panel-default item-view" data-id="" data-tag="">
    <div class="panel-heading">
    {{ trans('forms.object_details', ['object' => $form['item']['title_' . env('APP_LOCALE')] ?? $form['item']['title']]) }}
    </div>
    <div class="panel-body">
        <div class="row">
            @foreach ($form['view_fields'] as $view_field)
                @if ($view_field['type'] == 'text')
                    <div class="col-sm-3 col-xs-12 edit-form-only">
                        <div class="form-group">
                            <label for="{{ $form['item']['code'] }}_{{ $view_field['code'] }}_view_#id#_#tag#">{{ $view_field['title_' . env('APP_LOCALE')] ?? $view_field['title'] }}</label>
                            <div class="form-control input-sm input-view">
                                <div id="{{ $form['item']['code'] }}_{{ $view_field['code'] }}_view_#id#_#tag#" class="form-control input-sm input-view-insider"></div>
                            </div>
                        </div>
                    </div>
                @endif
                @if ($view_field['type'] == 'glyphicon')
                    <div class="col-sm-3 col-xs-12 edit-form-only item-min-height-fix">
                        <div class="form-group">
                            <label for="{{ $form['item']['code'] }}_{{ $view_field['code'] }}_view_#id#_#tag#">{{ $view_field['title_' . env('APP_LOCALE')] ?? $view_field['title'] }}</label>
                            <div id="{{ $form['item']['code'] }}_{{ $view_field['code'] }}_view_#id#_#tag#"></div>
                        </div>
                    </div>
                @endif
            @endforeach
        </div>
        @foreach ($form['view_fields'] as $view_field)
            @if ($view_field['type'] == 'textarea')
                <div class="row edit-form-only">
                    <div class="col-sm-12 col-xs-12">
                        <div class="form-group">
                            <label for="{{ $form['item']['code'] }}_{{ $view_field['code'] }}_view_#id#_#tag#">{{ $view_field['title_' . env('APP_LOCALE')] ?? $view_field['title'] }}</label>
                            <div id="{{ $form['item']['code'] }}_{{ $view_field['code'] }}_view_#id#_#tag#" class="form-control input-sm view-textarea">></div>
                        </div>
                    </div>
                </div>
            @endif
            @if (in_array($view_field['type'], ['json', 'object']))
                <div class="row edit-form-only">
                    <div class="col-sm-12 col-xs-12">
                        <div class="form-group">
                            <label for="{{ $form['item']['code'] }}_{{ $view_field['code'] }}_view_#id#_#tag#">{{ $view_field['title_' . env('APP_LOCALE')] ?? $view_field['title'] }}</label>
                            <div id="{{ $form['item']['code'] }}_{{ $view_field['code'] }}_view_#id#_#tag#"><pre></pre></div>
                        </div>
                    </div>
                </div>
            @endif
        @endforeach
    </div>
</div>

<div class="panel panel-default item-view" data-id="">
    <div class="panel-body">
        <div class="row">
            <div class="col-sm-12 col-xs-12">
                <div class="form-group">
                    @foreach ($form['actions'] as $action)
                        @if ($action['type'] == 'form')
                            <input type="button" class="btn btn-primary btn-sm rdb-button" data="item-action" data-code="{{ $action['code'] }}" value="{{ $action['title'] }}">
                        @endif
                        @if ($action['type'] == 'import')
                            <input type="button" class="btn btn-primary btn-sm rdb-button" data="item-action" data-code="{{ $action['code'] }}" value="{{ $action['title'] }}">
                        @endif
                        @if ($action['type'] == 'export')
                            <input type="button" class="btn btn-primary btn-sm rdb-button" data="item-action" data-code="{{ $action['code'] }}" value="{{ $action['title'] }}">
                        @endif
                        @if ($action['type'] == 'api')
                            <input type="button" class="btn btn-primary btn-sm rdb-button" data="item-action" data-code="{{ $action['code'] }}" value="{{ $action['title'] }}" style="display: none">
                        @endif
                        @if ($action['type'] == 'confirm_api')
                            <input type="button" class="btn btn-primary btn-sm rdb-button" data="item-action" data-code="{{ $action['code'] }}" value="{{ $action['title'] }}" style="display: none">
                        @endif
                    @endforeach
                    @if (false)
                    <input type="button" class="btn btn-primary btn-sm rdb-button" data="item-edit" value="{{ trans('forms.edit') }}">
                    @endif
                    <input type="button" class="btn btn-primary btn-sm rdb-button" data="item-close" value="{{ trans('forms.close') }}">
                </div>
            </div>
        </div>
    </div>
</div>

