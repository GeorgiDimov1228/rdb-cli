network:
    version: 2
    ethernets:
        @foreach ($ethernets as $eth)
        eth{{ $eth['number'] }}:
            dhcp4: false
            addresses:
                @foreach ($eth['addresses'] as $address)
                - {{ $address }}
                @endforeach
            @if (isset($eth['routes']))
            routes:
                @foreach ($eth['routes'] as $route)
                - to: {{ $route['to'] }}
                  via: {{ $route['via'] }}
                @endforeach
            @endif
            @if (isset($eth['nameservers']))
            nameservers:
                addresses:
                    @foreach ($eth['nameservers'] as $nameserver)
                    - {{ $nameserver }}
                    @endforeach
            @endif
        @endif
