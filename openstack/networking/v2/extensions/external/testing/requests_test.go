package testing

import (
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/extensions/external"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/extensions/mtu"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/networks"
	th "github.com/gophercloud/gophercloud/v2/testhelper"
)

func TestListExternal(t *testing.T) {
	var iTrue = true

	networkListOpts := networks.ListOpts{
		ID: "d32019d3-bc6e-4319-9c1d-6722fc136a22",
	}

	listOpts := external.ListOptsExt{
		ListOptsBuilder: networkListOpts,
		External:        &iTrue,
	}

	actual, err := listOpts.ToNetworkListQuery()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, ExpectedListOpts, actual)
}

func TestListNestedExtensions(t *testing.T) {
	var iTrue = true

	networkListOpts := networks.ListOpts{
		ID:   "d32019d3-bc6e-4319-9c1d-6722fc136a22",
		Name: "private",
	}

	listOpts := external.ListOptsExt{
		ListOptsBuilder: mtu.ListOptsExt{
			ListOptsBuilder: networkListOpts,
			MTU:             1500,
		},
		External: &iTrue,
	}

	actual, err := listOpts.ToNetworkListQuery()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "?id=d32019d3-bc6e-4319-9c1d-6722fc136a22&mtu=1500&name=private&router%3Aexternal=true", actual)
}

func TestListNilListOptsBuilder(t *testing.T) {
	var iTrue = true

	listOpts := external.ListOptsExt{
		External: &iTrue,
	}

	actual, err := listOpts.ToNetworkListQuery()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, "?router%3Aexternal=true", actual)
}
