# Client Vms Resources
# Generated from RDB CLI on 2025-08-05 17:01:10

resource "rdb_client_vms" "redis_24_04_sof_01" {
  hostname = "Redis-24.04-SOF-01"
  cloud_provider_id = 121
  dc_id = 1
  net0_id = 678
  vm_image_id = 76
  cloud_region_id = 631
  ssh_key_id = 3136
  product_id = 332
  net1_id = 1038
  product_group_id = 32
  vpc_id = 2
  trial = 0
  users = {1816 = {"created_at":"2025-05-16T19:18:23.000000Z","email":"emil.parvanov7@gmail.com","email_verified_at":"2025-05-16 19:18:31","id":1816,"name":null,"pivot":{"user_id":1816,"vm_id":30616},"source_domain":"radibase.com","updated_at":"2025-05-16T19:18:24.000000Z","verification_token":null,"verified":1}}
  pm_cluster_id = 136
  v2 = 0
  disk_type_id = 76
  can_update = true
  disk_type_name = "Ceph-Pool"
  bare_metal = 0
  can_delete = false
  uuid = "b6cfe670-41e5-11f0-aa15-e5c7a93b067b"
  pm_node_id = 496
  source_domain = "radibase.com"
  vm_ints = {90107 = {"active":1,"bridge_int_id":null,"code":"eth0","created_at":"2025-06-05T08:19:05.000000Z","dhcp":0,"gateway":null,"id":90107,"int_type_id":1,"ips":{"108257":{"active":1,"address":"79.124.42.155","code":null,"created_at":"2025-06-05T08:19:06.000000Z","id":108257,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":678,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-05T08:19:06.000000Z","uuid":"bfb222a0-41e5-11f0-99f2-c594e751b220","vm_id":30616,"vm_int_id":90107,"vm_name":"Redis-24.04-SOF-01","vpc_id":2}},"macaddress":null,"name":"eth0","nameserver_set_id":null,"net_id":678,"number":0,"pm_cluster_id":136,"pm_node_bridge_int_id":4967,"pm_node_id":496,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-05T08:19:05.000000Z","uuid":"bf283c70-41e5-11f0-9b60-ab3a063c9be3","vm_id":30616,"vm_name":"Redis-24.04-SOF-01","vpc_id":2}, 90137 = {"active":1,"bridge_int_id":null,"code":"eth1","created_at":"2025-06-05T08:19:07.000000Z","dhcp":0,"gateway":null,"id":90137,"int_type_id":1,"ips":{"108287":{"active":1,"address":"10.0.163.107","code":null,"created_at":"2025-06-05T08:19:09.000000Z","id":108287,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":1038,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-05T08:19:09.000000Z","uuid":"c15ff790-41e5-11f0-aa7c-f72b4c086b47","vm_id":30616,"vm_int_id":90137,"vm_name":"Redis-24.04-SOF-01","vpc_id":2}},"macaddress":null,"name":"eth1","nameserver_set_id":null,"net_id":1038,"number":1,"pm_cluster_id":136,"pm_node_bridge_int_id":12527,"pm_node_id":496,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-05T08:19:07.000000Z","uuid":"bfe44c80-41e5-11f0-8c87-f9a44f114a7d","vm_id":30616,"vm_name":"Redis-24.04-SOF-01","vpc_id":2}}
  dedicated = 0
  template = 0
  connect_mode = "ssh"
  external = 0
  updated_at = "2025-06-05 08:29:15"

  # Metadata for Ansible integration
  # hostname = "Redis-24.04-SOF-01"
  # ansible_groups = ["client_vms"]
}

resource "rdb_client_vms" "redis_cluster_sof_01" {
  hostname = "Redis-cluster-SOF-01"
  product_group_id = 32
  vpc_id = 2
  cloud_provider_id = 121
  dc_id = 1
  net0_id = 678
  vm_image_id = 1
  cloud_region_id = 631
  ssh_key_id = 3136
  product_id = 332
  net1_id = 1038
  v2 = 0
  template = 0
  connect_mode = "ssh"
  uuid = "11035f00-41ec-11f0-b996-efc9ebac96d1"
  bare_metal = 0
  pm_node_id = 436
  external = 0
  dedicated = 0
  source_domain = "radibase.com"
  disk_type_id = 76
  can_delete = false
  users = {1816 = {"created_at":"2025-05-16T19:18:23.000000Z","email":"emil.parvanov7@gmail.com","email_verified_at":"2025-05-16 19:18:31","id":1816,"name":null,"pivot":{"user_id":1816,"vm_id":30706},"source_domain":"radibase.com","updated_at":"2025-05-16T19:18:24.000000Z","verification_token":null,"verified":1}}
  trial = 0
  can_update = true
  pm_cluster_id = 136
  disk_type_name = "Ceph-Pool"
  updated_at = "2025-06-05 09:14:27"
  vm_ints = {90407 = {"active":1,"bridge_int_id":null,"code":"eth0","created_at":"2025-06-05T09:04:33.000000Z","dhcp":0,"gateway":null,"id":90407,"int_type_id":1,"ips":{"108557":{"active":1,"address":"79.124.42.156","code":null,"created_at":"2025-06-05T09:04:34.000000Z","id":108557,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":678,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-05T09:04:34.000000Z","uuid":"197ce420-41ec-11f0-b369-35255316bceb","vm_id":30706,"vm_int_id":90407,"vm_name":"Redis-cluster-SOF-01","vpc_id":2}},"macaddress":null,"name":"eth0","nameserver_set_id":null,"net_id":678,"number":0,"pm_cluster_id":136,"pm_node_bridge_int_id":4847,"pm_node_id":436,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-05T09:04:33.000000Z","uuid":"18ede220-41ec-11f0-8f1a-4f1f8445c430","vm_id":30706,"vm_name":"Redis-cluster-SOF-01","vpc_id":2}, 90437 = {"active":1,"bridge_int_id":null,"code":"eth1","created_at":"2025-06-05T09:04:34.000000Z","dhcp":0,"gateway":null,"id":90437,"int_type_id":1,"ips":{"108587":{"active":1,"address":"10.0.163.108","code":null,"created_at":"2025-06-05T09:04:35.000000Z","id":108587,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":1038,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-05T09:04:35.000000Z","uuid":"1a33c8c0-41ec-11f0-9547-efa899435807","vm_id":30706,"vm_int_id":90437,"vm_name":"Redis-cluster-SOF-01","vpc_id":2}},"macaddress":null,"name":"eth1","nameserver_set_id":null,"net_id":1038,"number":1,"pm_cluster_id":136,"pm_node_bridge_int_id":12407,"pm_node_id":436,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-05T09:04:34.000000Z","uuid":"199b7b70-41ec-11f0-ac9a-6d49bf734dcf","vm_id":30706,"vm_name":"Redis-cluster-SOF-01","vpc_id":2}}

  # Metadata for Ansible integration
  # hostname = "Redis-cluster-SOF-01"
  # ansible_groups = ["client_vms"]
}

resource "rdb_client_vms" "kube3_dv_master_1" {
  hostname = "kube3-dv-master-1"
  cloud_provider_id = 121
  dc_id = 1
  net0_id = 678
  vm_image_id = 76
  cloud_region_id = 631
  ssh_key_id = 2
  product_id = 332
  net1_id = 1038
  product_group_id = 32
  vpc_id = 2
  v2 = 0
  queue_slot_name = "Slot 1 (SOF 1 process)"
  dedicated = 0
  queue_slot_id = 17
  trial = 0
  external = 0
  updated_at = "2025-07-06 09:05:05"
  post_installation_id = 286
  vm_managed_type_id = 136
  can_update = true
  can_delete = false
  bare_metal = 0
  disk_type_id = 76
  users = {1816 = {"created_at":"2025-05-16T19:18:23.000000Z","email":"emil.parvanov7@gmail.com","email_verified_at":"2025-05-16 19:18:31","id":1816,"name":null,"pivot":{"user_id":1816,"vm_id":31007},"source_domain":"radibase.com","updated_at":"2025-05-16T19:18:24.000000Z","verification_token":null,"verified":1}}
  pm_node_id = 2
  template = 0
  post_config = "{\n    \"vars\": {\n        \"kube_node_type\": \"Master\",\n        \"main_master\": \"1\",\n        \"main_master_ip\": \"\",\n        \"kube_version\": \"1.33\",\n        \"kube_token\": \"\",\n        \"config_file\": \"\\/etc\\/rancher\\/rke2\\/config.yaml\"\n    }\n}"
  pm_cluster_id = 62
  uuid = "6e00aa10-43da-11f0-8225-9d4997e5a81f"
  disk_type_name = "Ceph-Pool"
  vm_ints = {91127 = {"active":1,"bridge_int_id":null,"code":"eth0","created_at":"2025-06-07T20:03:15.000000Z","dhcp":0,"gateway":null,"id":91127,"int_type_id":1,"ips":{"109277":{"active":1,"address":"79.124.42.120","code":null,"created_at":"2025-06-07T20:03:17.000000Z","id":109277,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":678,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T20:03:17.000000Z","uuid":"73d1af70-43da-11f0-be44-cd764c8dd3ba","vm_id":31007,"vm_int_id":91127,"vm_name":"kube3-dv-master-1","vpc_id":2}},"macaddress":null,"name":"eth0","nameserver_set_id":null,"net_id":678,"number":0,"pm_cluster_id":136,"pm_node_bridge_int_id":4847,"pm_node_id":436,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T20:03:15.000000Z","uuid":"72788580-43da-11f0-8b40-c3f03f6e4144","vm_id":31007,"vm_name":"kube3-dv-master-1","vpc_id":2}, 91157 = {"active":1,"bridge_int_id":null,"code":"eth1","created_at":"2025-06-07T20:03:17.000000Z","dhcp":0,"gateway":null,"id":91157,"int_type_id":1,"ips":{"109307":{"active":1,"address":"10.0.163.118","code":null,"created_at":"2025-06-07T20:03:18.000000Z","id":109307,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":1038,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T20:03:18.000000Z","uuid":"749caa10-43da-11f0-8592-01010d4de651","vm_id":31007,"vm_int_id":91157,"vm_name":"kube3-dv-master-1","vpc_id":2}},"macaddress":null,"name":"eth1","nameserver_set_id":null,"net_id":1038,"number":1,"pm_cluster_id":136,"pm_node_bridge_int_id":12407,"pm_node_id":436,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T20:03:17.000000Z","uuid":"73fafbe0-43da-11f0-8a0a-99a095ae035d","vm_id":31007,"vm_name":"kube3-dv-master-1","vpc_id":2}, 96888 = {"active":1,"bridge_int_id":null,"code":"eth2","created_at":"2025-07-05T12:23:49.000000Z","dhcp":0,"gateway":null,"id":96888,"int_type_id":1,"ips":{"115038":{"active":1,"address":null,"code":null,"created_at":"2025-07-05T12:23:49.000000Z","id":115038,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":null,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-07-05T12:23:49.000000Z","uuid":"e795e040-599a-11f0-8021-a1dd7af6b176","vm_id":31007,"vm_int_id":96888,"vm_name":"kube3-dv-master-1","vpc_id":null}},"macaddress":null,"name":"eth2","nameserver_set_id":null,"net_id":null,"number":2,"pm_cluster_id":null,"pm_node_bridge_int_id":null,"pm_node_id":null,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-07-05T12:23:49.000000Z","uuid":"e76fa3c0-599a-11f0-b816-1978ffae2e21","vm_id":31007,"vm_name":"kube3-dv-master-1","vpc_id":null}}
  source_domain = "radibase.com"
  post_installation_name = "RKE2"

  # Metadata for Ansible integration
  # hostname = "kube3-dv-master-1"
  # ansible_groups = ["client_vms"]
}

resource "rdb_client_vms" "kube3_dv_master_2" {
  hostname = "kube3-dv-master-2"
  cloud_region_id = 631
  ssh_key_id = 2
  product_id = 332
  net1_id = 1038
  product_group_id = 32
  vpc_id = 2
  cloud_provider_id = 121
  dc_id = 1
  net0_id = 678
  vm_image_id = 76
  external = 0
  pm_cluster_id = 62
  template = 0
  v2 = 0
  vm_ints = {91187 = {"active":1,"bridge_int_id":null,"code":"eth0","created_at":"2025-06-07T20:16:13.000000Z","dhcp":0,"gateway":null,"id":91187,"int_type_id":1,"ips":{"109337":{"active":1,"address":"79.124.42.121","code":null,"created_at":"2025-06-07T20:16:14.000000Z","id":109337,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":678,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T20:16:14.000000Z","uuid":"43300360-43dc-11f0-9a54-df0c5b79b8e5","vm_id":31037,"vm_int_id":91187,"vm_name":"kube3-dv-master-2","vpc_id":2}},"macaddress":null,"name":"eth0","nameserver_set_id":null,"net_id":678,"number":0,"pm_cluster_id":136,"pm_node_bridge_int_id":4967,"pm_node_id":496,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T20:16:13.000000Z","uuid":"42522870-43dc-11f0-bbce-6bebdfe5b897","vm_id":31037,"vm_name":"kube3-dv-master-2","vpc_id":2}, 91217 = {"active":1,"bridge_int_id":null,"code":"eth1","created_at":"2025-06-07T20:16:15.000000Z","dhcp":0,"gateway":null,"id":91217,"int_type_id":1,"ips":{"109367":{"active":1,"address":"10.0.163.119","code":null,"created_at":"2025-06-07T20:16:17.000000Z","id":109367,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":1038,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T20:16:17.000000Z","uuid":"450a8920-43dc-11f0-9063-b712e414c249","vm_id":31037,"vm_int_id":91217,"vm_name":"kube3-dv-master-2","vpc_id":2}},"macaddress":null,"name":"eth1","nameserver_set_id":null,"net_id":1038,"number":1,"pm_cluster_id":136,"pm_node_bridge_int_id":12527,"pm_node_id":496,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T20:16:15.000000Z","uuid":"43570e60-43dc-11f0-8a30-6bdc4685ecf8","vm_id":31037,"vm_name":"kube3-dv-master-2","vpc_id":2}, 96918 = {"active":1,"bridge_int_id":null,"code":"eth2","created_at":"2025-07-05T12:25:17.000000Z","dhcp":0,"gateway":null,"id":96918,"int_type_id":1,"ips":{"115068":{"active":1,"address":null,"code":null,"created_at":"2025-07-05T12:25:17.000000Z","id":115068,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":null,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-07-05T12:25:17.000000Z","uuid":"1c2c8910-599b-11f0-86fa-b98e6dbd0c09","vm_id":31037,"vm_int_id":96918,"vm_name":"kube3-dv-master-2","vpc_id":null}},"macaddress":null,"name":"eth2","nameserver_set_id":null,"net_id":null,"number":2,"pm_cluster_id":null,"pm_node_bridge_int_id":null,"pm_node_id":null,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-07-05T12:25:17.000000Z","uuid":"1bedc590-599b-11f0-9e6f-175c632607bb","vm_id":31037,"vm_name":"kube3-dv-master-2","vpc_id":null}}
  vm_managed_type_id = 136
  can_delete = false
  pm_node_id = 2
  post_installation_name = "RKE2"
  updated_at = "2025-07-05 14:05:07"
  users = {1816 = {"created_at":"2025-05-16T19:18:23.000000Z","email":"emil.parvanov7@gmail.com","email_verified_at":"2025-05-16 19:18:31","id":1816,"name":null,"pivot":{"user_id":1816,"vm_id":31037},"source_domain":"radibase.com","updated_at":"2025-05-16T19:18:24.000000Z","verification_token":null,"verified":1}}
  bare_metal = 0
  source_domain = "radibase.com"
  post_installation_id = 286
  disk_type_name = "Ceph-Pool"
  post_config = "{\n    \"vars\": {\n        \"kube_node_type\": \"Master\",\n        \"main_master\": \"\",\n        \"main_master_ip\": \"10.0.163.118\",\n        \"kube_version\": \"1.33\",\n        \"kube_token\": \"K1078d2c2597b4ce5858d7b3c71597ac8c1c1ab570ebeb1cd74f0d68e1d23abfb5a::server:d069e227de12f3ee240d5b9ad0017c99\\n\",\n        \"config_file\": \"\\/etc\\/rancher\\/rke2\\/config.yaml\"\n    }\n}"
  queue_slot_id = 17
  can_update = true
  dedicated = 0
  uuid = "3ada7c30-43dc-11f0-b0ae-35d92f02e76f"
  trial = 0
  disk_type_id = 76
  queue_slot_name = "Slot 1 (SOF 1 process)"

  # Metadata for Ansible integration
  # hostname = "kube3-dv-master-2"
  # ansible_groups = ["client_vms"]
}

resource "rdb_client_vms" "kube3_dv_master_3" {
  hostname = "kube3-dv-master-3"
  product_group_id = 32
  vpc_id = 2
  cloud_provider_id = 121
  dc_id = 1
  net0_id = 678
  vm_image_id = 76
  cloud_region_id = 631
  ssh_key_id = 2
  product_id = 332
  net1_id = 1038
  vm_ints = {91247 = {"active":1,"bridge_int_id":null,"code":"eth0","created_at":"2025-06-07T20:28:32.000000Z","dhcp":0,"gateway":null,"id":91247,"int_type_id":1,"ips":{"109397":{"active":1,"address":"79.124.42.110","code":null,"created_at":"2025-06-07T20:28:34.000000Z","id":109397,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":678,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T20:28:34.000000Z","uuid":"fc2b6aa0-43dd-11f0-93c2-5b5f2e9826db","vm_id":31067,"vm_int_id":91247,"vm_name":"kube3-dv-master-3","vpc_id":2}},"macaddress":null,"name":"eth0","nameserver_set_id":null,"net_id":678,"number":0,"pm_cluster_id":136,"pm_node_bridge_int_id":4847,"pm_node_id":436,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T20:28:32.000000Z","uuid":"fade8ec0-43dd-11f0-9e81-151ae25151de","vm_id":31067,"vm_name":"kube3-dv-master-3","vpc_id":2}, 91277 = {"active":1,"bridge_int_id":null,"code":"eth1","created_at":"2025-06-07T20:28:34.000000Z","dhcp":0,"gateway":null,"id":91277,"int_type_id":1,"ips":{"109427":{"active":1,"address":"10.0.163.120","code":null,"created_at":"2025-06-07T20:28:36.000000Z","id":109427,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":1038,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T20:28:36.000000Z","uuid":"fd455e10-43dd-11f0-a93b-91badd9d492d","vm_id":31067,"vm_int_id":91277,"vm_name":"kube3-dv-master-3","vpc_id":2}},"macaddress":null,"name":"eth1","nameserver_set_id":null,"net_id":1038,"number":1,"pm_cluster_id":136,"pm_node_bridge_int_id":12407,"pm_node_id":436,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T20:28:34.000000Z","uuid":"fc4a29d0-43dd-11f0-83d2-39c77f3a7863","vm_id":31067,"vm_name":"kube3-dv-master-3","vpc_id":2}, 96947 = {"active":1,"bridge_int_id":null,"code":"eth2","created_at":"2025-07-05T16:39:46.000000Z","dhcp":0,"gateway":null,"id":96947,"int_type_id":1,"ips":{"115097":{"active":1,"address":null,"code":null,"created_at":"2025-07-05T16:39:47.000000Z","id":115097,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":null,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-07-05T16:39:47.000000Z","uuid":"a9830060-59be-11f0-a0c7-f7f105dbd614","vm_id":31067,"vm_int_id":96947,"vm_name":"kube3-dv-master-3","vpc_id":null}},"macaddress":null,"name":"eth2","nameserver_set_id":null,"net_id":null,"number":2,"pm_cluster_id":null,"pm_node_bridge_int_id":null,"pm_node_id":null,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-07-05T16:39:46.000000Z","uuid":"a9675040-59be-11f0-9d57-036ea9e056b0","vm_id":31067,"vm_name":"kube3-dv-master-3","vpc_id":null}}
  bare_metal = 0
  source_domain = "radibase.com"
  disk_type_id = 76
  vm_managed_type_id = 136
  post_config = "{\n    \"vars\": {\n        \"kube_node_type\": \"Master\",\n        \"main_master\": \"\",\n        \"main_master_ip\": \"10.0.163.118\",\n        \"kube_version\": \"1.33\",\n        \"kube_token\": \"K1078d2c2597b4ce5858d7b3c71597ac8c1c1ab570ebeb1cd74f0d68e1d23abfb5a::server:d069e227de12f3ee240d5b9ad0017c99\\n\",\n        \"config_file\": \"\\/etc\\/rancher\\/rke2\\/config.yaml\"\n    }\n}"
  v2 = 0
  dedicated = 0
  can_update = true
  post_installation_name = "RKE2"
  uuid = "f44b33c0-43dd-11f0-80ca-5f484836c447"
  post_installation_id = 286
  pm_cluster_id = 62
  updated_at = "2025-07-06 21:05:06"
  pm_node_id = 2
  external = 0
  can_delete = false
  disk_type_name = "Ceph-Pool"
  template = 0
  queue_slot_name = "Slot 1 (SOF 1 process)"
  users = {1816 = {"created_at":"2025-05-16T19:18:23.000000Z","email":"emil.parvanov7@gmail.com","email_verified_at":"2025-05-16 19:18:31","id":1816,"name":null,"pivot":{"user_id":1816,"vm_id":31067},"source_domain":"radibase.com","updated_at":"2025-05-16T19:18:24.000000Z","verification_token":null,"verified":1}}
  queue_slot_id = 17
  trial = 0

  # Metadata for Ansible integration
  # hostname = "kube3-dv-master-3"
  # ansible_groups = ["client_vms"]
}

resource "rdb_client_vms" "kube3_dv_worker_1" {
  hostname = "kube3-dv-worker-1"
  net0_id = 678
  vm_image_id = 76
  cloud_region_id = 631
  ssh_key_id = 2
  product_id = 332
  net1_id = 1038
  product_group_id = 32
  vpc_id = 2
  cloud_provider_id = 121
  dc_id = 1
  v2 = 0
  trial = 0
  external = 0
  dedicated = 0
  template = 0
  vm_managed_type_id = 136
  post_installation_name = "RKE2"
  bare_metal = 0
  post_installation_id = 286
  updated_at = "2025-07-06 22:05:06"
  uuid = "88157980-43df-11f0-9959-192e22c65bc5"
  disk_type_name = "Ceph-Pool"
  users = {1816 = {"created_at":"2025-05-16T19:18:23.000000Z","email":"emil.parvanov7@gmail.com","email_verified_at":"2025-05-16 19:18:31","id":1816,"name":null,"pivot":{"user_id":1816,"vm_id":31097},"source_domain":"radibase.com","updated_at":"2025-05-16T19:18:24.000000Z","verification_token":null,"verified":1}}
  disk_type_id = 76
  pm_cluster_id = 62
  post_config = "{\n    \"vars\": {\n        \"kube_node_type\": \"Worker\",\n        \"main_master\": \"\",\n        \"main_master_ip\": \"10.0.163.118\",\n        \"kube_version\": \"1.33\",\n        \"kube_token\": \"K1078d2c2597b4ce5858d7b3c71597ac8c1c1ab570ebeb1cd74f0d68e1d23abfb5a::server:d069e227de12f3ee240d5b9ad0017c99\\n\",\n        \"config_file\": \"\\/etc\\/rancher\\/rke2\\/config.yaml\"\n    }\n}"
  can_delete = false
  pm_node_id = 2
  source_domain = "radibase.com"
  can_update = true
  vm_ints = {91307 = {"active":1,"bridge_int_id":null,"code":"eth0","created_at":"2025-06-07T20:39:48.000000Z","dhcp":0,"gateway":null,"id":91307,"int_type_id":1,"ips":{"109457":{"active":1,"address":"79.124.42.144","code":null,"created_at":"2025-06-07T20:39:51.000000Z","id":109457,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":678,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T20:39:51.000000Z","uuid":"8f74cf10-43df-11f0-add2-616548e3c833","vm_id":31097,"vm_int_id":91307,"vm_name":"kube3-dv-worker-1","vpc_id":2}},"macaddress":null,"name":"eth0","nameserver_set_id":null,"net_id":678,"number":0,"pm_cluster_id":136,"pm_node_bridge_int_id":4967,"pm_node_id":496,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T20:39:48.000000Z","uuid":"8db3c570-43df-11f0-9e75-8fee7313a810","vm_id":31097,"vm_name":"kube3-dv-worker-1","vpc_id":2}, 91337 = {"active":1,"bridge_int_id":null,"code":"eth1","created_at":"2025-06-07T20:39:51.000000Z","dhcp":0,"gateway":null,"id":91337,"int_type_id":1,"ips":{"109487":{"active":1,"address":"10.0.163.121","code":null,"created_at":"2025-06-07T20:39:53.000000Z","id":109487,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":1038,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T20:39:53.000000Z","uuid":"90ceb010-43df-11f0-ac05-21253828037d","vm_id":31097,"vm_int_id":91337,"vm_name":"kube3-dv-worker-1","vpc_id":2}},"macaddress":null,"name":"eth1","nameserver_set_id":null,"net_id":1038,"number":1,"pm_cluster_id":136,"pm_node_bridge_int_id":12527,"pm_node_id":496,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T20:39:51.000000Z","uuid":"8f980e20-43df-11f0-9311-615cdf9e2333","vm_id":31097,"vm_name":"kube3-dv-worker-1","vpc_id":2}}

  # Metadata for Ansible integration
  # hostname = "kube3-dv-worker-1"
  # ansible_groups = ["client_vms"]
}

resource "rdb_client_vms" "kube3_dv_worker_2" {
  hostname = "kube3-dv-worker-2"
  vpc_id = 2
  cloud_provider_id = 121
  dc_id = 1
  net0_id = 678
  vm_image_id = 76
  cloud_region_id = 631
  ssh_key_id = 2
  product_id = 332
  net1_id = 1038
  product_group_id = 32
  disk_type_id = 76
  pm_node_id = 2
  uuid = "1aabb3f0-43e1-11f0-abf7-438af303a4b3"
  users = {1816 = {"created_at":"2025-05-16T19:18:23.000000Z","email":"emil.parvanov7@gmail.com","email_verified_at":"2025-05-16 19:18:31","id":1816,"name":null,"pivot":{"user_id":1816,"vm_id":31127},"source_domain":"radibase.com","updated_at":"2025-05-16T19:18:24.000000Z","verification_token":null,"verified":1}}
  v2 = 0
  bare_metal = 0
  post_installation_name = "RKE2"
  pm_cluster_id = 62
  template = 0
  source_domain = "radibase.com"
  post_config = "{\n    \"vars\": {\n        \"kube_node_type\": \"Worker\",\n        \"main_master\": \"\",\n        \"main_master_ip\": \"10.0.163.118\",\n        \"kube_version\": \"1.33\",\n        \"kube_token\": \"K1078d2c2597b4ce5858d7b3c71597ac8c1c1ab570ebeb1cd74f0d68e1d23abfb5a::server:d069e227de12f3ee240d5b9ad0017c99\\n\",\n        \"config_file\": \"\\/etc\\/rancher\\/rke2\\/config.yaml\"\n    }\n}"
  can_delete = false
  vm_managed_type_id = 136
  can_update = true
  updated_at = "2025-07-06 23:05:08"
  post_installation_id = 286
  external = 0
  disk_type_name = "Ceph-Pool"
  trial = 0
  vm_ints = {91367 = {"active":1,"bridge_int_id":null,"code":"eth0","created_at":"2025-06-07T20:51:03.000000Z","dhcp":0,"gateway":null,"id":91367,"int_type_id":1,"ips":{"109517":{"active":1,"address":"79.124.42.145","code":null,"created_at":"2025-06-07T20:51:05.000000Z","id":109517,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":678,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T20:51:05.000000Z","uuid":"211e2ac0-43e1-11f0-939e-a38a2b1534dd","vm_id":31127,"vm_int_id":91367,"vm_name":"kube3-dv-worker-2","vpc_id":2}},"macaddress":null,"name":"eth0","nameserver_set_id":null,"net_id":678,"number":0,"pm_cluster_id":136,"pm_node_bridge_int_id":4847,"pm_node_id":436,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T20:51:03.000000Z","uuid":"20773d80-43e1-11f0-994b-f399f0cd6197","vm_id":31127,"vm_name":"kube3-dv-worker-2","vpc_id":2}, 91397 = {"active":1,"bridge_int_id":null,"code":"eth1","created_at":"2025-06-07T20:51:05.000000Z","dhcp":0,"gateway":null,"id":91397,"int_type_id":1,"ips":{"109547":{"active":1,"address":"10.0.163.122","code":null,"created_at":"2025-06-07T20:51:06.000000Z","id":109547,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":1038,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T20:51:06.000000Z","uuid":"21eae6b0-43e1-11f0-bfb1-a93883aeb157","vm_id":31127,"vm_int_id":91397,"vm_name":"kube3-dv-worker-2","vpc_id":2}},"macaddress":null,"name":"eth1","nameserver_set_id":null,"net_id":1038,"number":1,"pm_cluster_id":136,"pm_node_bridge_int_id":12407,"pm_node_id":436,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T20:51:05.000000Z","uuid":"2153ef40-43e1-11f0-93a3-7f50a0a4f965","vm_id":31127,"vm_name":"kube3-dv-worker-2","vpc_id":2}}
  dedicated = 0

  # Metadata for Ansible integration
  # hostname = "kube3-dv-worker-2"
  # ansible_groups = ["client_vms"]
}

resource "rdb_client_vms" "rancher_gui" {
  hostname = "Rancher-GUI"
  product_group_id = 32
  vpc_id = 2
  cloud_provider_id = 121
  dc_id = 1
  net0_id = 678
  vm_image_id = 76
  cloud_region_id = 631
  ssh_key_id = 3136
  product_id = 331
  net1_id = 1038
  can_update = true
  trial = 0
  dedicated = 0
  disk_type_name = "Ceph-Pool"
  external = 0
  template = 0
  pm_cluster_id = 136
  source_domain = "radibase.com"
  updated_at = "2025-05-29 13:21:08"
  v2 = 0
  bare_metal = 0
  connect_mode = "ssh"
  disk_type_id = 76
  users = {1816 = {"created_at":"2025-05-16T19:18:23.000000Z","email":"emil.parvanov7@gmail.com","email_verified_at":"2025-05-16 19:18:31","id":1816,"name":null,"pivot":{"user_id":1816,"vm_id":29176},"source_domain":"radibase.com","updated_at":"2025-05-16T19:18:24.000000Z","verification_token":null,"verified":1}}
  can_delete = false
  pm_node_id = 436
  vm_ints = {87047 = {"active":1,"bridge_int_id":null,"code":"eth0","created_at":"2025-05-29T13:09:17.000000Z","dhcp":0,"gateway":null,"id":87047,"int_type_id":1,"ips":{"105197":{"active":1,"address":"79.124.42.140","code":null,"created_at":"2025-05-29T13:09:18.000000Z","id":105197,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":678,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-05-29T13:09:18.000000Z","uuid":"2130a1b0-3c8e-11f0-b9af-eb56a8eeff6f","vm_id":29176,"vm_int_id":87047,"vm_name":"Rancher-GUI","vpc_id":2}},"macaddress":null,"name":"eth0","nameserver_set_id":null,"net_id":678,"number":0,"pm_cluster_id":136,"pm_node_bridge_int_id":4847,"pm_node_id":436,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-05-29T13:09:17.000000Z","uuid":"209c5fa0-3c8e-11f0-81b1-dda954645af3","vm_id":29176,"vm_name":"Rancher-GUI","vpc_id":2}, 87077 = {"active":1,"bridge_int_id":null,"code":"eth1","created_at":"2025-05-29T13:09:19.000000Z","dhcp":0,"gateway":null,"id":87077,"int_type_id":1,"ips":{"105227":{"active":1,"address":"10.0.163.66","code":null,"created_at":"2025-05-29T13:09:21.000000Z","id":105227,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":1038,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-05-29T13:09:21.000000Z","uuid":"22aba820-3c8e-11f0-8fa9-e7cf75fd85c9","vm_id":29176,"vm_int_id":87077,"vm_name":"Rancher-GUI","vpc_id":2}},"macaddress":null,"name":"eth1","nameserver_set_id":null,"net_id":1038,"number":1,"pm_cluster_id":136,"pm_node_bridge_int_id":12407,"pm_node_id":436,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-05-29T13:09:19.000000Z","uuid":"21594860-3c8e-11f0-bddf-d3aaaabde75f","vm_id":29176,"vm_name":"Rancher-GUI","vpc_id":2}}
  uuid = "18a849b0-3c8e-11f0-8f62-8f324b214bd5"

  # Metadata for Ansible integration
  # hostname = "Rancher-GUI"
  # ansible_groups = ["client_vms"]
}

resource "rdb_client_vms" "redis_cluster_ams_01" {
  hostname = "Redis-cluster-AMS-01"
  product_group_id = 182
  vpc_id = 32
  cloud_provider_id = 121
  dc_id = 61
  net0_id = 706
  vm_image_id = 1
  cloud_region_id = 691
  ssh_key_id = 3136
  product_id = 1382
  net1_id = 1067
  connect_mode = "ssh"
  vm_ints = {90467 = {"active":1,"bridge_int_id":null,"code":"eth0","created_at":"2025-06-05T09:06:19.000000Z","dhcp":0,"gateway":null,"id":90467,"int_type_id":1,"ips":{"108617":{"active":1,"address":"79.124.43.110","code":null,"created_at":"2025-06-05T09:06:20.000000Z","id":108617,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":706,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-05T09:06:20.000000Z","uuid":"58d78970-41ec-11f0-889e-31c3f7c3748f","vm_id":30707,"vm_int_id":90467,"vm_name":"Redis-cluster-AMS-01","vpc_id":32}},"macaddress":null,"name":"eth0","nameserver_set_id":null,"net_id":706,"number":0,"pm_cluster_id":92,"pm_node_bridge_int_id":5147,"pm_node_id":272,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-05T09:06:19.000000Z","uuid":"58432610-41ec-11f0-807a-3d875b9c882c","vm_id":30707,"vm_name":"Redis-cluster-AMS-01","vpc_id":32}, 90497 = {"active":1,"bridge_int_id":null,"code":"eth1","created_at":"2025-06-05T09:06:21.000000Z","dhcp":0,"gateway":null,"id":90497,"int_type_id":1,"ips":{"108647":{"active":1,"address":"10.1.157.51","code":null,"created_at":"2025-06-05T09:06:22.000000Z","id":108647,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":1067,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-05T09:06:22.000000Z","uuid":"59bf29d0-41ec-11f0-972b-8163a5088abe","vm_id":30707,"vm_int_id":90497,"vm_name":"Redis-cluster-AMS-01","vpc_id":32}},"macaddress":null,"name":"eth1","nameserver_set_id":null,"net_id":1067,"number":1,"pm_cluster_id":92,"pm_node_bridge_int_id":12947,"pm_node_id":272,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-05T09:06:21.000000Z","uuid":"5921f2d0-41ec-11f0-a721-ffd28823f29e","vm_id":30707,"vm_name":"Redis-cluster-AMS-01","vpc_id":32}}
  pm_node_id = 272
  can_update = true
  bare_metal = 0
  template = 0
  disk_type_name = "LVM-Thin"
  uuid = "509b7f10-41ec-11f0-b6e9-cf1cdbce8dd3"
  dedicated = 0
  can_delete = false
  source_domain = "radibase.com"
  external = 0
  users = {1816 = {"created_at":"2025-05-16T19:18:23.000000Z","email":"emil.parvanov7@gmail.com","email_verified_at":"2025-05-16 19:18:31","id":1816,"name":null,"pivot":{"user_id":1816,"vm_id":30707},"source_domain":"radibase.com","updated_at":"2025-05-16T19:18:24.000000Z","verification_token":null,"verified":1}}
  trial = 0
  v2 = 0
  pm_cluster_id = 92
  disk_type_id = 31
  updated_at = "2025-06-05 09:16:06"

  # Metadata for Ansible integration
  # hostname = "Redis-cluster-AMS-01"
  # ansible_groups = ["client_vms"]
}

resource "rdb_client_vms" "kube3_dv_worker_3" {
  hostname = "kube3-dv-worker-3"
  cloud_provider_id = 121
  dc_id = 1
  net0_id = 678
  vm_image_id = 76
  cloud_region_id = 631
  ssh_key_id = 2
  product_id = 332
  net1_id = 1038
  product_group_id = 32
  vpc_id = 2
  source_domain = "radibase.com"
  template = 0
  vm_managed_type_id = 136
  pm_node_id = 2
  disk_type_id = 76
  trial = 0
  v2 = 0
  bare_metal = 0
  disk_type_name = "Ceph-Pool"
  external = 0
  vm_ints = {91427 = {"active":1,"bridge_int_id":null,"code":"eth0","created_at":"2025-06-07T21:01:52.000000Z","dhcp":0,"gateway":null,"id":91427,"int_type_id":1,"ips":{"109577":{"active":1,"address":"79.124.42.146","code":null,"created_at":"2025-06-07T21:01:53.000000Z","id":109577,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":678,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T21:01:53.000000Z","uuid":"a3bbc8a0-43e2-11f0-961a-5d1c9bb233a8","vm_id":31157,"vm_int_id":91427,"vm_name":"kube3-dv-worker-3","vpc_id":2}},"macaddress":null,"name":"eth0","nameserver_set_id":null,"net_id":678,"number":0,"pm_cluster_id":136,"pm_node_bridge_int_id":4967,"pm_node_id":496,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T21:01:52.000000Z","uuid":"a3157cc0-43e2-11f0-b2d6-0f773a4e4634","vm_id":31157,"vm_name":"kube3-dv-worker-3","vpc_id":2}, 91457 = {"active":1,"bridge_int_id":null,"code":"eth1","created_at":"2025-06-07T21:01:53.000000Z","dhcp":0,"gateway":null,"id":91457,"int_type_id":1,"ips":{"109607":{"active":1,"address":"10.0.163.123","code":null,"created_at":"2025-06-07T21:01:55.000000Z","id":109607,"lxc_id":null,"lxc_int_id":null,"lxc_name":"","name":null,"net_id":1038,"number":0,"pm_cluster_id":null,"pm_node_id":null,"pm_node_int_id":null,"pm_node_name":"","source_domain":"radibase.com","updated_at":"2025-06-07T21:01:55.000000Z","uuid":"a4a194d0-43e2-11f0-b0af-2d934527079c","vm_id":31157,"vm_int_id":91457,"vm_name":"kube3-dv-worker-3","vpc_id":2}},"macaddress":null,"name":"eth1","nameserver_set_id":null,"net_id":1038,"number":1,"pm_cluster_id":136,"pm_node_bridge_int_id":12527,"pm_node_id":496,"route_set_id":null,"source_domain":"radibase.com","updated_at":"2025-06-07T21:01:53.000000Z","uuid":"a3e22060-43e2-11f0-b1b0-859a3895f0e4","vm_id":31157,"vm_name":"kube3-dv-worker-3","vpc_id":2}}
  updated_at = "2025-07-06 22:05:06"
  post_installation_id = 286
  can_delete = false
  pm_cluster_id = 62
  can_update = true
  dedicated = 0
  uuid = "9d0e3610-43e2-11f0-86ab-27fad747d3ad"
  post_installation_name = "RKE2"
  post_config = "{\n    \"vars\": {\n        \"kube_node_type\": \"Worker\",\n        \"main_master\": \"\",\n        \"main_master_ip\": \"10.0.163.118\",\n        \"kube_version\": \"1.33\",\n        \"kube_token\": \"K1078d2c2597b4ce5858d7b3c71597ac8c1c1ab570ebeb1cd74f0d68e1d23abfb5a::server:d069e227de12f3ee240d5b9ad0017c99\\n\",\n        \"config_file\": \"\\/etc\\/rancher\\/rke2\\/config.yaml\"\n    }\n}"
  users = {1816 = {"created_at":"2025-05-16T19:18:23.000000Z","email":"emil.parvanov7@gmail.com","email_verified_at":"2025-05-16 19:18:31","id":1816,"name":null,"pivot":{"user_id":1816,"vm_id":31157},"source_domain":"radibase.com","updated_at":"2025-05-16T19:18:24.000000Z","verification_token":null,"verified":1}}

  # Metadata for Ansible integration
  # hostname = "kube3-dv-worker-3"
  # ansible_groups = ["client_vms"]
}

