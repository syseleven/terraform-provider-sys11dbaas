package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestDatabaseResource(t *testing.T) {
	resourceName := acctest.RandomWithPrefix("create_read")
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
				enabled = false
		}
		public_networking = {
			enabled       = true
			allowed_cidrs = [
				"0.0.0.0/0"
			]
		}
	}

	service_config = {
		disksize   = 25
		flavor     = "SCS-2V-4-50n"
		region     = "dus2"
	}
}
`, resourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "name", resourceName),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.instances", "1"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.type", "postgresql"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.version", "17.4"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.public_networking.allowed_cidrs.0", "0.0.0.0/0"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "status", "ClusterIsReady"),

					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "uuid"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "created_at"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "created_by"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "last_modified_at"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "last_modified_by"),
				),
			},
			// ImportState testing
			{
				ResourceName: "sys11dbaas_database.test",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					resource, ok := s.RootModule().Resources["sys11dbaas_database.test"]
					if !ok {
						return "", fmt.Errorf("failed to find test resource in state")
					}
					return resource.Primary.Attributes["uuid"], nil
				},
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "uuid",
				ImportStateVerifyIgnore:              []string{"application_config.password"},
			},
			// Update and Read testing
			{
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
				enabled = false
		}
		public_networking = {
			enabled            = true
			allowed_cidrs      = [
				"1.1.1.1/32"
			]
		}
	}
		
	service_config = {
		disksize   = 25
		flavor     = "SCS-2V-4-50n"
		region     = "dus2"
	}
}
`, resourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.public_networking.enabled", "true"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.public_networking.allowed_cidrs.0", "1.1.1.1/32"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "status", "ClusterIsReady"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestDatabaseResourceWithNetworkMigration(t *testing.T) {
	resourceName := acctest.RandomWithPrefix("migrate_network")
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
				enabled = false
		}
		public_networking = {
				enabled = true
		}
	}

	service_config = {
		disksize   = 25
		flavor     = "SCS-2V-4-50n"
		region     = "dus2"
		remote_ips = ["0.0.0.0/0"]
	}
}
`, resourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "name", resourceName),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.instances", "1"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.type", "postgresql"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.version", "17.4"),
					resource.TestCheckNoResourceAttr("sys11dbaas_database.test", "application_config.public_networking.#"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "service_config.remote_ips.0", "0.0.0.0/0"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "status", "ClusterIsReady"),

					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "uuid"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "created_at"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "created_by"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "last_modified_at"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "last_modified_by"),
				),
			},
			// Update and Read testing
			{
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"

		private_networking = {
				enabled = false
		}
		public_networking = {
				enabled       = true
				allowed_cidrs = ["0.0.0.0/0"]
		}
	}
		
	service_config = {
		disksize = 25
		flavor   = "SCS-2V-4-50n"
		region   = "dus2"
	}
}
`, resourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.public_networking.enabled", "true"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.public_networking.allowed_cidrs.0", "0.0.0.0/0"),
					resource.TestCheckNoResourceAttr("sys11dbaas_database.test", "service_config.remote_ips"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "status", "ClusterIsReady"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestDatabaseResourceWithLegacyNetworking(t *testing.T) {
	resourceName := acctest.RandomWithPrefix("create_read")
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
  name = "%s"
  application_config = {
    instances = 1
    type      = "postgresql"
    version   = 17.4
    password  = "test_test_test_test"
		private_networking = {
				enabled = false
		}
		public_networking = {
				enabled = true
		}
  }

  service_config = {
    disksize   = 25
    flavor     = "SCS-2V-4-50n"
    region     = "dus2"
    remote_ips = ["0.0.0.0/0"]
  }
}
`, resourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "name", resourceName),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.instances", "1"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.type", "postgresql"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.version", "17.4"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "service_config.remote_ips.0", "0.0.0.0/0"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "status", "ClusterIsReady"),

					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "uuid"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "created_at"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "created_by"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "last_modified_at"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "last_modified_by"),
				),
			},
			// Update and Read testing
			{
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
				enabled = false
		}
		public_networking = {
				enabled = true
		}
	}
		
	service_config = {
		disksize   = 25
		flavor     = "SCS-2V-4-50n"
		region     = "dus2"
		remote_ips = ["1.1.1.1/32"]
	}
}
`, resourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "service_config.remote_ips.0", "1.1.1.1/32"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "status", "ClusterIsReady"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestDatabaseCheckCompatibilityWithRelease(t *testing.T) {
	resourceName := acctest.RandomWithPrefix("release_compatibility")
	resource.ParallelTest(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"sys11dbaas": {
						Source: "syseleven/sys11dbaas",
					},
				},
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
	}

	service_config = {
		disksize   = 25
		flavor     = "SCS-2V-4-50n"
		region     = "dus2"
		remote_ips = ["0.0.0.0/0"]
	}
}
`, resourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "name", resourceName),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.instances", "1"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.type", "postgresql"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "application_config.version", "17.4"),
					resource.TestCheckNoResourceAttr("sys11dbaas_database.test", "service_config.public_networking"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "service_config.remote_ips.0", "0.0.0.0/0"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "status", "ClusterIsReady"),

					// Verify dynamic values have any value set in the state.
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "uuid"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "created_at"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "created_by"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "last_modified_at"),
					resource.TestCheckResourceAttrSet("sys11dbaas_database.test", "last_modified_by"),
				),
			},
			{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
				enabled = false
		}
		public_networking = {
				enabled = true
		}
	}
		
	service_config = {
		disksize   = 25
		flavor     = "SCS-2V-4-50n"
		region     = "dus2"
		remote_ips = ["1.1.1.1/32"]
	}
}
`, resourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("sys11dbaas_database.test", "service_config.public_networking"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "service_config.remote_ips.0", "1.1.1.1/32"),
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "status", "ClusterIsReady"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestDatabaseResource_RegionFallback(t *testing.T) {
	resourceName := acctest.RandomWithPrefix("region_fallback")
	testAccProviderConfig := func(defaultRegion string) string {
		return fmt.Sprintf(`
			provider "sys11dbaas" {
				region = "%s"
			}
		`, defaultRegion)
	}

	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig("ham1") + fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
	name = "%s-provider_region"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
			enabled = false
		}
		public_networking = {
			enabled       = true
			allowed_cidrs = ["0.0.0.0/0"]
		}
	}

	service_config = {
		disksize   = 25
		flavor     = "SCS-2V-4-50n"
	}
}
				`, resourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "service_config.region", "ham1"),
				),
			},
		},
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig("ham1") + fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
	name = "%s-resource_region"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
			enabled = false
		}
		public_networking = {
			enabled = true
			allowed_cidrs = ["0.0.0.0/0"]
		}
	}

	service_config = {
		disksize   = 25
		region     = "dus2"
		flavor     = "SCS-2V-4-50n"
	}
}
				`, resourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.test", "service_config.region", "dus2"),
				),
			},
		},
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "sys11dbaas_database" "test" {
	name = "%s-missing_region"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
			enabled = false
		}
		public_networking = {
			enabled       = true
			allowed_cidrs = ["0.0.0.0/0"]
		}
	}

	service_config = {
		disksize   = 25
		flavor     = "SCS-2V-4-50n"
	}
}
				`, resourceName),
				ExpectError: regexp.MustCompile("Missing Region Configuration"),
			},
		},
	})
}

func TestDatabaseResource_Recovery(t *testing.T) {
	resourceNameSource := acctest.RandomWithPrefix("create_recovery_source")
	resourceNameRecovery := acctest.RandomWithPrefix("create_recovered_db")
	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create recovery Source DB
			{
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "recovery_source" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
			enabled = false
		}
		public_networking = {
			enabled	      = true
			allowed_cidrs = ["0.0.0.0/0"]
		}
	}
	service_config = {
		disksize = 25
		flavor   = "SCS-2V-4-50n"
		region   = "dus2"
	}
}
`, resourceNameSource),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.recovery_source", "name", resourceNameSource),
					resource.TestCheckResourceAttr("sys11dbaas_database.recovery_source", "status", "ClusterIsReady"),
				),
			},
			// Test conflicting target validation
			{
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "recovery_source" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
			enabled = false
		}
		public_networking = {
			enabled	= true
			allowed_cidrs = ["0.0.0.0/0"]
		}
	}
	service_config = {
		disksize = 25
		flavor   = "SCS-2V-4-50n"
		region   = "dus2"
	}
}
	resource "sys11dbaas_database" "recovery" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		recovery = {
			source      = resource.sys11dbaas_database.recovery_source.uuid
			target_time = "2026-11-18T16:24:00.000Z"
			target_name = "restore_point"
			target_lsn  = "000000010000000000000001"
			target_xid  = "1004"
		}
		private_networking = {
			enabled = false
		}
		public_networking = {
			enabled = true
			allowed_cidrs = ["0.0.0.0/0"]
		}
	}
	service_config = {
		disksize = 25
		flavor   = "SCS-2V-4-50n"
		region   = "dus2"
	}
}
`, resourceNameSource, resourceNameRecovery),
				ExpectError: regexp.MustCompile("These attributes cannot be configured together"),
			},
			// Test successfull full recovery (no target will recover to latest known backup state)
			{
				Config: providerConfig + fmt.Sprintf(`
resource "sys11dbaas_database" "recovery_source" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		private_networking = {
			enabled = false
		}
		public_networking = {
			enabled	= true
			allowed_cidrs = ["0.0.0.0/0"]
		}
	}
	service_config = {
		disksize = 25
		flavor   = "SCS-2V-4-50n"
		region   = "dus2"
	}
}
resource "sys11dbaas_database" "recovery" {
	name = "%s"
	application_config = {
		instances = 1
		type      = "postgresql"
		version   = 17.4
		password  = "test_test_test_test"
		recovery = {
			source = resource.sys11dbaas_database.recovery_source.uuid
		}
		private_networking = {
			enabled = false
		}
		public_networking = {
			enabled	= true
			allowed_cidrs = ["0.0.0.0/0"]
		}
	}
	service_config = {
		disksize  = 25
		flavor    = "SCS-2V-4-50n"
		region    = "dus2"
	}
}
`, resourceNameSource, resourceNameRecovery),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sys11dbaas_database.recovery", "name", resourceNameRecovery),
					resource.TestCheckResourceAttr("sys11dbaas_database.recovery", "status", "ClusterIsReady"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}
