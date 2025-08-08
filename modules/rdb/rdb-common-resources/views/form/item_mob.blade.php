    <tr data-id="#id#">
        <td>
            <table class="table table-pricing text-center">
                <tbody>
                <tr data-id="#id#">
                    @foreach ($form['list_fields'] as $list_field)
                        <td><span class="lbl fw-bold">{{ $list_field['title_' . env('APP_LOCALE')] ?? $list_field['title'] }}</span><span data="{{ $list_field['code'] }}"></span></td>
                    @endforeach
                    <td>
                        <a href="#" class="rdb-button" data="item-view" data-code="" style="display: none">
                            <span class="glyphicon glyphicon-file"></span>
                        </a>
                        @if (!isset($form['form']['edit_quick']) || $form['form']['add_quick'])
                            <a href="#" class="rdb-button" data="item-edit-quick" data-code="" style="display: none">
                                <span class="glyphicon glyphicon-pencil"></span>
                            </a>
                        @endif
                        <a href="#" class="rdb-button" data="item-edit" data-code="" style="display: none">
                            <span class="glyphicon glyphicon-edit"></span>
                        </a>
                        <a href="#" class="rdb-button" data="item-delete" data-code="" style="display: none">
                            <span class="glyphicon glyphicon-trash"></span>
                        </a>
                        @if (!isset($form['form']['edit_quick']) || $form['form']['edit_quick'])
                            <a href="#" class="rdb-button" data="item-save-quick" data-code="" style="display: none">
                                <span class="glyphicon glyphicon-ok"></span>
                            </a>
                        @endif
                        @if (!isset($form['form']['edit_quick']) || $form['form']['edit_quick'])
                            <a href="#" class="rdb-button" data="item-cancel-quick" data-code="" style="display: none">
                                <span class="glyphicon glyphicon-remove"></span>
                            </a>
                        @endif
                        <a href="#" class="rdb-button" data="search-select" data-code="" style="display: none">
                            <span class="glyphicon glyphicon-pushpin"></span>
                        </a>
                        @if (false)
                            <span class="glyphicon glyphicon-repeat glyphicon-spin" style="color: green"></span>
                        @endif
                    </td>
                </tr>
                </tbody>
            </table>
        </td>
    </tr>
