//go:build acceptance || networking || security

package extensions

import (
	"context"
	"strings"
	"testing"

	"github.com/gophercloud/gophercloud/v2/internal/acceptance/clients"
	networking "github.com/gophercloud/gophercloud/v2/internal/acceptance/openstack/networking/v2"
	"github.com/gophercloud/gophercloud/v2/internal/acceptance/tools"
	"github.com/gophercloud/gophercloud/v2/internal/ptr"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/extensions/security/addressgroups"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/extensions/security/groups"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/extensions/security/rules"
	th "github.com/gophercloud/gophercloud/v2/testhelper"
)

func TestSecurityGroupsCreateUpdateDelete(t *testing.T) {
	client, err := clients.NewNetworkV2Client()
	th.AssertNoErr(t, err)

	group, err := CreateSecurityGroup(t, client)
	th.AssertNoErr(t, err)
	defer DeleteSecurityGroup(t, client, group.ID)
	th.AssertTrue(t, group.Stateful)

	rule, err := CreateSecurityGroupRule(t, client, group.ID)
	th.AssertNoErr(t, err)
	defer DeleteSecurityGroupRule(t, client, rule.ID)

	rules, err := CreateSecurityGroupRulesBulk(t, client, group.ID)
	th.AssertNoErr(t, err)
	for _, r := range rules {
		defer DeleteSecurityGroupRule(t, client, r.ID)
	}

	tools.PrintResource(t, group)

	var name = "Update group"
	var description = ""
	updateOpts := groups.UpdateOpts{
		Name:        &name,
		Description: &description,
		Stateful:    new(bool),
	}

	newGroup, err := groups.Update(context.TODO(), client, group.ID, updateOpts).Extract()
	th.AssertNoErr(t, err)

	tools.PrintResource(t, newGroup)
	th.AssertEquals(t, newGroup.Name, name)
	th.AssertEquals(t, newGroup.Description, description)
	th.AssertFalse(t, newGroup.Stateful)

	listOpts := groups.ListOpts{}
	allPages, err := groups.List(client, listOpts).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allGroups, err := groups.ExtractGroups(allPages)
	th.AssertNoErr(t, err)

	var found bool
	for _, group := range allGroups {
		if group.ID == newGroup.ID {
			found = true
		}
	}

	th.AssertTrue(t, found)
}

func TestSecurityGroupRulesICMP(t *testing.T) {
	client, err := clients.NewNetworkV2Client()
	th.AssertNoErr(t, err)

	group, err := CreateSecurityGroup(t, client)
	th.AssertNoErr(t, err)
	defer DeleteSecurityGroup(t, client, group.ID)

	tests := []struct {
		name     string
		icmpType *int
		icmpCode *int
	}{
		{"any type, any code", nil, nil},
		{"type 0, code 0", ptr.To(0), ptr.To(0)},
		{"type 8, any code", ptr.To(8), nil},
		{"type 8, code 0", ptr.To(8), ptr.To(0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createOpts := rules.CreateOpts{
				Direction:    "ingress",
				EtherType:    rules.EtherType4,
				SecGroupID:   group.ID,
				PortRangeMin: tt.icmpType,
				PortRangeMax: tt.icmpCode,
				Protocol:     rules.ProtocolICMP,
			}

			created, err := rules.Create(context.TODO(), client, createOpts).Extract()
			th.AssertNoErr(t, err)
			defer DeleteSecurityGroupRule(t, client, created.ID)

			rule, err := rules.Get(context.TODO(), client, created.ID).Extract()
			th.AssertNoErr(t, err)

			tools.PrintResource(t, rule)
			th.AssertDeepEquals(t, tt.icmpType, rule.PortRangeMin)
			th.AssertDeepEquals(t, tt.icmpCode, rule.PortRangeMax)
		})
	}
}

func TestSecurityGroupsPort(t *testing.T) {
	client, err := clients.NewNetworkV2Client()
	th.AssertNoErr(t, err)

	network, err := networking.CreateNetwork(t, client)
	th.AssertNoErr(t, err)
	defer networking.DeleteNetwork(t, client, network.ID)

	subnet, err := networking.CreateSubnet(t, client, network.ID)
	th.AssertNoErr(t, err)
	defer networking.DeleteSubnet(t, client, subnet.ID)

	group, err := CreateSecurityGroup(t, client)
	th.AssertNoErr(t, err)
	defer DeleteSecurityGroup(t, client, group.ID)

	rule, err := CreateSecurityGroupRule(t, client, group.ID)
	th.AssertNoErr(t, err)
	defer DeleteSecurityGroupRule(t, client, rule.ID)

	port, err := CreatePortWithSecurityGroup(t, client, network.ID, subnet.ID, group.ID)
	th.AssertNoErr(t, err)
	defer networking.DeletePort(t, client, port.ID)

	tools.PrintResource(t, port)
}

func TestSecurityGroupsRevision(t *testing.T) {
	client, err := clients.NewNetworkV2Client()
	th.AssertNoErr(t, err)

	// Create a group
	group, err := CreateSecurityGroup(t, client)
	th.AssertNoErr(t, err)
	defer DeleteSecurityGroup(t, client, group.ID)

	tools.PrintResource(t, group)

	// Store the current revision number.
	oldRevisionNumber := group.RevisionNumber

	// Update the group without revision number.
	// This should work.
	newName := tools.RandomString("TESTACC-", 8)
	newDescription := ""
	updateOpts := &groups.UpdateOpts{
		Name:        &newName,
		Description: &newDescription,
	}
	group, err = groups.Update(context.TODO(), client, group.ID, updateOpts).Extract()
	th.AssertNoErr(t, err)

	tools.PrintResource(t, group)

	// This should fail due to an old revision number.
	newDescription = "new description"
	updateOpts = &groups.UpdateOpts{
		Description:    &newDescription,
		RevisionNumber: &oldRevisionNumber,
	}
	_, err = groups.Update(context.TODO(), client, group.ID, updateOpts).Extract()
	th.AssertErr(t, err)
	if !strings.Contains(err.Error(), "RevisionNumberConstraintFailed") {
		t.Fatalf("expected to see an error of type RevisionNumberConstraintFailed, but got the following error instead: %v", err)
	}

	// Reread the group to show that it did not change.
	group, err = groups.Get(context.TODO(), client, group.ID).Extract()
	th.AssertNoErr(t, err)

	tools.PrintResource(t, group)

	// This should work because now we do provide a valid revision number.
	newDescription = "new description"
	updateOpts = &groups.UpdateOpts{
		Name:           new(string),
		Description:    &newDescription,
		RevisionNumber: &group.RevisionNumber,
	}
	group, err = groups.Update(context.TODO(), client, group.ID, updateOpts).Extract()
	th.AssertNoErr(t, err)

	tools.PrintResource(t, group)

	th.AssertEquals(t, "", group.Name)
	th.AssertEquals(t, group.Description, newDescription)
}

func TestSecurityAddressGroups(t *testing.T) {
	client, err := clients.NewNetworkV2Client()
	th.AssertNoErr(t, err)

	group, err := CreateSecurityAddressGroup(t, client)
	th.AssertNoErr(t, err)
	defer DeleteSecurityAddressGroup(t, client, group.ID)

	tools.PrintResource(t, group)
	th.AssertFalse(t, group.CreatedAt.IsZero())
	th.AssertFalse(t, group.UpdatedAt.IsZero())

	name := "Update group"
	description := ""
	updateOpts := addressgroups.UpdateOpts{
		Name:        &name,
		Description: &description,
	}
	newGroup, err := addressgroups.Update(context.TODO(), client, group.ID, updateOpts).Extract()
	th.AssertNoErr(t, err)
	tools.PrintResource(t, newGroup)

	th.AssertEquals(t, newGroup.Name, name)
	th.AssertEquals(t, newGroup.Description, description)

	listOpts := addressgroups.ListOpts{}
	allPages, err := addressgroups.List(client, listOpts).AllPages(context.TODO())
	th.AssertNoErr(t, err)
	allGroups, err := addressgroups.ExtractGroups(allPages)
	th.AssertNoErr(t, err)

	var found = -1
	for i, v := range allGroups {
		if v.ID == group.ID {
			found = i
			break
		}
	}
	if found == -1 {
		t.Fatalf("Expected to find group %s in the list of groups", group.ID)
	}

	th.AssertEquals(t, allGroups[found].Name, newGroup.Name)
	th.AssertEquals(t, allGroups[found].Description, newGroup.Description)
	th.AssertDeepEquals(t, allGroups[found].Addresses, newGroup.Addresses)

	// Test that we can add a new address to the group.
	newAddresses := []string{
		"192.168.170.0/24",
	}
	addAddressOpts := addressgroups.UpdateAddressesOpts{
		Addresses: newAddresses,
	}
	updatedGroup, err := addressgroups.AddAddresses(context.TODO(), client, group.ID, addAddressOpts).Extract()
	th.AssertNoErr(t, err)
	tools.PrintResource(t, updatedGroup)

	// Check that the new address was added.
	expectedAddresses := append(group.Addresses, newAddresses...)
	th.AssertDeepEquals(t, updatedGroup.Addresses, expectedAddresses)

	// Test that we can remove an address from the group.
	removeAddressOpts := addressgroups.UpdateAddressesOpts{
		Addresses: newAddresses,
	}
	updatedGroup, err = addressgroups.RemoveAddresses(context.TODO(), client, group.ID, removeAddressOpts).Extract()
	th.AssertNoErr(t, err)
	tools.PrintResource(t, updatedGroup)

	// Check that the address was removed.
	expectedAddresses = group.Addresses
	th.AssertDeepEquals(t, updatedGroup.Addresses, expectedAddresses)

	// Verify that the group exists.
	_, err = addressgroups.Get(context.TODO(), client, group.ID).Extract()
	th.AssertNoErr(t, err)
}
