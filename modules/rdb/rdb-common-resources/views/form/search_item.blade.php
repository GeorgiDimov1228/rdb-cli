    <tr data-item-id="#item_id#">
        @foreach ($list_fields as $list_field)
            <td data="{{ $list_field['code'] }}"></td>
        @endforeach
        <td>
            <a href="#" data="item-select">Select</a>
        </td>
    </tr>
