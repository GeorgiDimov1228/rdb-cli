Summary
   # create vm

   ./rdb client_vm create \
      --dc_id 1 \
      --hostname "gd-runner" \
      --net0_id 678 \
      --product_id 331 \
      --ssh_key_id 3586 \
      --vm_image_id 1 \
      --cloud_provider_id 121 \
      --cloud_region_id 631 \
      --product_group_id 32 \
      --vpc_id 2 \
      --debug 
      
  ./rdb client_vm update 34703 --product_group_id 32 --product_id 303 --vm_image_id 1 --debug
  ./rdb client_vm resize_vm 34703 --debug
  ./rdb client_vm delete_vm 34703 --debug

     ID 34703
  | Parameter           | ID   | Code         | Name                    |
  |---------------------|------|--------------|-------------------------|
  | --dc_id             | 1    | SOF1         | SOF1                    |
  | --net0_id           | 678  | thouse2      | Telehouse 2             |
  | --product_id        | 302  | Z1-VM1-SOF1  | Z1-1CPU-1RAM-25SSD-SOF1 |
  | --ssh_key_id        | 3406 | -            | georgi_dimov            |
  | --vm_image_id       | 1    | ubuntu-22.04 | Ubuntu 22.04            |
  | --cloud_provider_id | 121  | radibase     | Radibase                |
  | --cloud_region_id   | 631  | sof          | Sofia                   |
  | --product_group_id  | 32   | VPS-SOF1     | VPS location SOF1       |
  | --vpc_id            | 2    | rdb          | RDB Bulgaria            |





  # Get product groups
  curl -H "Authorization: Bearer $(grep 'bearer_token:' config.yaml | cut -d'"' -f2)" \
       -H "Accept: application/json" \
       "https://box.radibase.com/api/sell/product_groups?limit=0&raw=1"

  # Get products for group 32 (SOF1 VPS)
  curl -H "Authorization: Bearer $(grep 'bearer_token:' config.yaml | cut -d'"' -f2)" \
       -H "Accept: application/json" \
       "https://box.radibase.com/api/sell/products?group_id=32&limit=0&raw=1"


    git submodule add -f https://git.zetdev.com/rdb/rdb-sell-resources modules/rdb/rdb-sell-resources    


   # Generate docs for a specific resource (markdown)
  ./rdb docs generate --resource client_vm --output ./test-docs
  # Generate docs for a specific resource (HTML)
  ./rdb docs generate --resource client_vm --format html --output ./test-html
  # Generate docs for ALL resources (markdown)
  ./rdb docs generate --output ./all-docs
  # Generate docs for ALL resources (HTML)
  ./rdb docs generate --format html --output ./all-html
  # Export command (HTML)
  ./rdb docs export --resource client_vm --output ./export-test
  # Test the main functionality
  ./rdb docs generate --resource client_vm --output ./test
  ./rdb docs generate --resource client_vm --format html --output ./test-html
  # Test markdown generation
  ./rdb docs generate --resource client_vm --output ./test-md
  # Test HTML generation  
  ./rdb docs generate --resource client_vm --format html --output ./test-html
  # Test export command
  ./rdb docs export --resource client_vm --output ./test-export
  # Test full documentation generation
  ./rdb docs generate --output ./full-docs