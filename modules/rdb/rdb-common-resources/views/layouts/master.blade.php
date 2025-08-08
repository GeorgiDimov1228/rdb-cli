<!doctype html>
<html>

<head>
<script>
function master() {
    window.top.location.href = "{{ env('MASTER_URL') }}/{{ $url }}";
}
</script>
</head>
<body onload="master()">
</body>
</html>
