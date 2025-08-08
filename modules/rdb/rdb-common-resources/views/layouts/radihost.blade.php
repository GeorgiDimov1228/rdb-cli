<!doctype html>
<html>
@if ((($_SERVER['HTTP_HOST'] !== env('IBOX_DOM')) || isset($form)) || !Auth::check()) 
    <head>
        <meta charset="utf-8">
        <meta name="robots" content="noindex, nofollow" />
        <meta name="viewport" content="width=device-width, initial-scale=1">
        <link rel="stylesheet" href="/css/rdb.css?ver={{ Str::random(6) }}">
        <link rel="stylesheet" href="{{ env('MASTER_URL') }}/classic/css/box/radihost.css?ver={{ Str::random(6) }}">
        <link rel="stylesheet" href="{{ env('MASTER_URL') }}/classic/css/box/style.css?ver={{ Str::random(6) }}">
        <link rel="stylesheet" href="{{ env('MASTER_URL') }}/classic/css/style-dual.css?ver={{ Str::random(6) }}">
        <link rel="stylesheet" href="/datepicker/css/datepicker.css">
        <link rel="stylesheet" href="/timepicker/css/bootstrap-timepicker.css">
        <link rel="stylesheet" href="/css/dots.css">
        <link rel="stylesheet" href="/tablesorter/themes/blue/style-min.css">
        @if (Auth::check())
        <script src="/js/rdb.js?ver=1"></script>
        <script>
            function defaultForm() {
                @if (isset($form))
                    rdb.showForm({ form_code: '{{ $form }}', form_type: 'item-list' });
                @endif
            }    
        </script>
        @endif
@yield('headers')
    </head>

    <body>
        <div class="notification-container" id="rdb-notifications"></div>
        <div class="loading-icon-container" id="loading-icon-container">
            <div class="lds-spinner"><div></div><div></div><div></div><div></div><div></div><div></div><div></div><div></div><div></div><div></div><div></div><div></div></div>
        </div>
        <div class="container">
            @if (Auth::check())
            @if ($_SERVER['HTTP_HOST'] !== env('IBOX_DOM'))
            <!-- Docs master nav -->
            <nav class="navbar navbar-default"  role="navigation" >
                <!-- Brand and toggle get grouped for better mobile display -->
                <div class="navbar-header">
                    <button type="button" class="navbar-toggle"
                            data-toggle="collapse"
                            data-target="#bs-example-navbar-collapse-1">
                        <span class="sr-only">Toggle navigation</span> <span
                            class="icon-bar"></span> <span class="icon-bar"></span>
                        <span class="icon-bar"></span>
                    </button>
                    <a class="navbar-brand" href="/">{{ env('MDOM') }}</a>
                </div>

                <!-- Collect the nav links, forms, and other content for toggling -->
                <div class="collapse navbar-collapse" id="bs-example-navbar-collapse-1">
                    <ul class="nav navbar-nav">
                        @foreach(Rdb\Models\MenuItem::prepareNavigation() as $group_code => $items)
                        <li class="dropdown  {{ Request::is(str_replace('group_', '', $group_code) . '*')  ? 'active' : '' }}">
                            <a href="#" class="dropdown-toggle"  data-toggle="dropdown">
                                {{ Lang::get('menu.' . $group_code) }} <b class="caret"></b>
                            </a>
                            <ul class="dropdown-menu">
                                @foreach($items as $item)
                                @if (false)
                                <li><a href="#" onclick="rdb.showForm({form_code: '{{ $item->code }}', form_type: 'item-list'});return false;"> {{ Lang::get('menu.' . $item->code) }}</a></li>
                                @endif
                                <li><a href="#" class="rdb-link" data-form-code="{{ $item->code }}" data-form-type="item-list"> {{ Lang::get('menu.' . $item->code) }}</a></li>
                                @endforeach
                            </ul>
                        </li>
                        @endforeach
                    </ul>

                    <ul class="nav navbar-nav navbar-right">
                        <li class="dropdown">
                            <a href="#" class="dropdown-toggle"  data-toggle="dropdown">
                                @if (Session::get('org_id', 0)) {{ Rdb\Models\Org::find(Session::get('org_id'))->name }}:{{ Auth::user()->email }} @else {{ Auth::user()->email }} @endif <b class="caret"></b></a>
                            <ul class="dropdown-menu">
                                @if (Session::get('org_id', 0))
                                    @foreach (Auth::user()->orgs()->where('org_id', '<>', Session::get('org_id'))->get() as $org)
                                        <li><a href="/sapi/common/users/org_login/{{ $org->id  }}"><span class="glyphicon glyphicon-user"></span> {{ $org->name }}:{{ Auth::user()->email }}</a></li>
                                    @endforeach
                                    <li><a href="/sapi/common/users/org_logout"><span class="glyphicon glyphicon-user"></span> {{ Auth::user()->email }}</a></li>
                                @else
                                    @foreach (Auth::user()->orgs()->get() as $org)
                                        <li><a href="/sapi/common/users/org_login/{{ $org->id  }}"><span class="glyphicon glyphicon-user"></span> {{ $org->name }}:{{ Auth::user()->email }}</a></li>
                                    @endforeach
                                @endif
                                <li><a href="/logout" onclick="event.preventDefault();document.getElementById('logout-form').submit();" class="logout-btn"><span class="glyphicon glyphicon-off"></span> Logout</a></li>
                                    <form id="logout-form" action="{{ route('logout') }}" method="POST" style="display: none;">
                                        {{ csrf_field() }}
                                    </form>
                            </ul>
                        </li>
                    </ul>
                </div>
                <!-- /.navbar-collapse -->

                @if (isset($breadcrumbs))
                <ul class="breadcrumb">
                    <li><a href="/"><span class="glyphicon glyphicon-home"></span></a></li>
                    @foreach ($breadcrumbs as $bc)
                    <li>{{ $bc }} </li>
                    @endforeach
                </ul>
                @endif
            </nav>    
            @endif
            @endif

            @if ($_SERVER['HTTP_HOST'] !== env('IBOX_DOM'))
                <div class="language-bar">
                @if(Rdb\Models\SiteGroup::where('type', 'languages-box')->where('active', 1)->first())
                    @foreach(Rdb\Models\SiteGroup::where('type', 'languages-box')->where('active', 1)->orderBy('number')->with('active_sites')->first()->active_sites as $site) 
                        <a href="{{ $site->url }}">
                            <img src="/img/flag-{{ $site->language_code }}.png" title="{{ $site->language }}">
                        </a>
                    @endforeach
                @endif    
                </div>
            @endif

            <div id="rdb-forms"></div>
            @yield('main')
        
        </div>    

        @yield('footers')
    </body>
@else
<head>
<script>
function login() {
    window.top.location.href = "{{ env('MASTER_URL') }}";
}
</script>
</head>
<body onload="login()">
</body>
@endif
</html>
