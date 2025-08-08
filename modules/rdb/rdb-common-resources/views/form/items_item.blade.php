<tr data-item-id="#item_id#">
        @foreach ($list_fields as $list_field)
            <td data="{{ $list_field['code'] }}"></td>
        @endforeach
        <td>
            <a href="#" data="item-edit-quick">
                <span class="glyphicon glyphicon-pencil"></span>
            </a>
            <a href="#" data="item-edit">
                <span class="glyphicon glyphicon-edit"></span>
            </a>
            <a href="#" data="item-delete">
                <span class="glyphicon glyphicon-trash"></span>
            </a>
            <a href="#" data="item-save" style="display: none">
                <span class="glyphicon glyphicon-ok"></span>
            </a>
            <a href="#" data="item-cancel" style="display: none">
                <span class="glyphicon glyphicon-remove"></span>
            </a>
        </td>
    </tr>
