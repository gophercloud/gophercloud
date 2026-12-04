//go:build acceptance || identity || users

package v3

import (
	"context"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/internal/acceptance/clients"
	"github.com/gophercloud/gophercloud/v2/internal/acceptance/tools"
	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/domains"
	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/federation"
	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/groups"
	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/projects"
	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/users"
	th "github.com/gophercloud/gophercloud/v2/testhelper"
)

func TestUsersList(t *testing.T) {
	clients.RequireAdmin(t)

	client, err := clients.NewIdentityV3Client()
	th.AssertNoErr(t, err)

	var iTrue = true
	listOpts := users.ListOpts{
		Enabled: &iTrue,
	}

	allPages, err := users.List(client, listOpts).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allUsers, err := users.ExtractUsers(allPages)
	th.AssertNoErr(t, err)

	var found bool
	for _, user := range allUsers {
		tools.PrintResource(t, user)
		tools.PrintResource(t, user.Extra)

		if user.Name == "admin" {
			found = true
		}
	}

	th.AssertTrue(t, found)

	listOpts.Filters = map[string]string{
		"name__contains": "dmi",
	}

	allPages, err = users.List(client, listOpts).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allUsers, err = users.ExtractUsers(allPages)
	th.AssertNoErr(t, err)

	found = false
	for _, user := range allUsers {
		tools.PrintResource(t, user)
		tools.PrintResource(t, user.Extra)

		if user.Name == "admin" {
			found = true
		}
	}

	th.AssertTrue(t, found)

	listOpts.Filters = map[string]string{
		"name__contains": "foo",
	}

	allPages, err = users.List(client, listOpts).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allUsers, err = users.ExtractUsers(allPages)
	th.AssertNoErr(t, err)

	found = false
	for _, user := range allUsers {
		tools.PrintResource(t, user)
		tools.PrintResource(t, user.Extra)

		if user.Name == "admin" {
			found = true
		}
	}

	th.AssertFalse(t, found)
}

func TestUsersGet(t *testing.T) {
	clients.RequireAdmin(t)

	client, err := clients.NewIdentityV3Client()
	th.AssertNoErr(t, err)

	allPages, err := users.List(client, nil).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allUsers, err := users.ExtractUsers(allPages)
	th.AssertNoErr(t, err)

	user := allUsers[0]
	p, err := users.Get(context.TODO(), client, user.ID).Extract()
	th.AssertNoErr(t, err)

	tools.PrintResource(t, p)

	th.AssertEquals(t, user.Name, p.Name)
}

func TestUserCRUD(t *testing.T) {
	clients.RequireAdmin(t)

	client, err := clients.NewIdentityV3Client()
	th.AssertNoErr(t, err)

	project, err := CreateProject(t, client, nil)
	th.AssertNoErr(t, err)
	defer DeleteProject(t, client, project.ID)

	tools.PrintResource(t, project)

	createOpts := users.CreateOpts{
		DefaultProjectID: project.ID,
		Description:      "test description",
		Password:         "foobar",
		DomainID:         "default",
		Options: map[users.Option]any{
			users.IgnorePasswordExpiry: true,
			users.MultiFactorAuthRules: []any{
				[]string{"password", "totp"},
				[]string{"password", "custom-auth-method"},
			},
		},
		Extra: map[string]any{
			"email": "jsmith@example.com",
		},
	}

	user, err := CreateUser(t, client, &createOpts)
	th.AssertNoErr(t, err)
	defer DeleteUser(t, client, user.ID)

	tools.PrintResource(t, user)
	tools.PrintResource(t, user.Extra)

	th.AssertEquals(t, user.Description, createOpts.Description)
	th.AssertEquals(t, user.DomainID, createOpts.DomainID)

	iFalse := false
	name := "newtestuser"
	description := ""
	updateOpts := users.UpdateOpts{
		Name:        name,
		Description: &description,
		Enabled:     &iFalse,
		Options: map[users.Option]any{
			users.MultiFactorAuthRules: nil,
		},
		Extra: map[string]any{
			"disabled_reason": "DDOS",
		},
	}

	newUser, err := users.Update(context.TODO(), client, user.ID, updateOpts).Extract()
	th.AssertNoErr(t, err)

	tools.PrintResource(t, newUser)
	tools.PrintResource(t, newUser.Extra)

	th.AssertEquals(t, newUser.Name, name)
	th.AssertEquals(t, newUser.Description, description)
	th.AssertEquals(t, newUser.Enabled, iFalse)
	th.AssertEquals(t, "DDOS", newUser.Extra["disabled_reason"])
}

func TestUserFederatedCRUD(t *testing.T) {
	clients.RequireAdmin(t)

	identityProviderID := tools.RandomString("TESTIDP-", 8)
	mappingID := tools.RandomString("TESTMAPPING-", 8)
	protocolID := tools.RandomString("testprotocol-", 8)

	client, err := clients.NewIdentityV3Client()
	th.AssertNoErr(t, err)

	mappingOpts := federation.CreateMappingOpts{
		Rules: []federation.MappingRule{
			{
				Local: []federation.RuleLocal{
					{User: &federation.RuleUser{Name: "{0}"}},
				},
				Remote: []federation.RuleRemote{
					{Type: "UserName"},
				},
			},
		},
	}
	_, err = federation.CreateMapping(context.TODO(), client, mappingID, mappingOpts).Extract()
	th.AssertNoErr(t, err)
	defer federation.DeleteMapping(context.TODO(), client, mappingID)

	// Use an explicit, disabled domain so it can be cleaned up afterwards;
	// Keystone does not delete the domain it auto-creates for an identity
	// provider.
	domain, err := CreateDomain(t, client, &domains.CreateOpts{Enabled: gophercloud.Disabled})
	th.AssertNoErr(t, err)
	defer DeleteDomain(t, client, domain.ID)

	_, err = federation.CreateIdentityProvider(context.TODO(), client, identityProviderID, federation.CreateIdentityProviderOpts{
		DomainID: domain.ID,
		Enabled:  gophercloud.Enabled,
	}).Extract()
	th.AssertNoErr(t, err)
	defer federation.DeleteIdentityProvider(context.TODO(), client, identityProviderID)

	_, err = federation.CreateProtocol(context.TODO(), client, identityProviderID, protocolID, federation.CreateProtocolOpts{
		MappingID: mappingID,
	}).Extract()
	th.AssertNoErr(t, err)
	defer federation.DeleteProtocol(context.TODO(), client, identityProviderID, protocolID)

	createOpts := users.CreateOpts{
		DomainID: "default",
		Federated: []users.Federated{
			{
				IdPID: identityProviderID,
				Protocols: []users.FederatedProtocol{
					{
						ProtocolID: protocolID,
						UniqueID:   tools.RandomString("unique-", 8),
					},
				},
			},
		},
	}

	user, err := CreateUser(t, client, &createOpts)
	th.AssertNoErr(t, err)
	defer DeleteUser(t, client, user.ID)

	tools.PrintResource(t, user)

	th.CheckDeepEquals(t, createOpts.Federated, user.Federated)

	// The untyped "federated" key is kept in Extra for backwards
	// compatibility.
	_, ok := user.Extra["federated"]
	th.CheckEquals(t, true, ok)

	actual, err := users.Get(context.TODO(), client, user.ID).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, createOpts.Federated, actual.Federated)

	federated := []users.Federated{
		{
			IdPID: identityProviderID,
			Protocols: []users.FederatedProtocol{
				{
					ProtocolID: protocolID,
					UniqueID:   tools.RandomString("updated-unique-", 8),
				},
			},
		},
	}
	updated, err := users.Update(context.TODO(), client, user.ID, users.UpdateOpts{
		Federated: federated,
	}).Extract()
	th.AssertNoErr(t, err)

	tools.PrintResource(t, updated)

	th.CheckDeepEquals(t, federated, updated.Federated)

	listOpts := users.ListOpts{
		IdPID:      identityProviderID,
		ProtocolID: protocolID,
		UniqueID:   federated[0].Protocols[0].UniqueID,
	}
	allPages, err := users.List(client, listOpts).AllPages(context.TODO())
	th.AssertNoErr(t, err)
	allUsers, err := users.ExtractUsers(allPages)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, len(allUsers))
	th.CheckEquals(t, user.ID, allUsers[0].ID)
}

func TestUserChangePassword(t *testing.T) {
	clients.RequireAdmin(t)

	client, err := clients.NewIdentityV3Client()
	th.AssertNoErr(t, err)

	createOpts := users.CreateOpts{
		Password: "secretsecret",
		DomainID: "default",
	}

	user, err := CreateUser(t, client, &createOpts)
	th.AssertNoErr(t, err)
	defer DeleteUser(t, client, user.ID)

	tools.PrintResource(t, user)
	tools.PrintResource(t, user.Extra)

	changePasswordOpts := users.ChangePasswordOpts{
		OriginalPassword: "secretsecret",
		Password:         "new_secretsecret",
	}
	err = users.ChangePassword(context.TODO(), client, user.ID, changePasswordOpts).ExtractErr()
	th.AssertNoErr(t, err)
}

func TestUsersGroups(t *testing.T) {
	clients.RequireAdmin(t)

	client, err := clients.NewIdentityV3Client()
	th.AssertNoErr(t, err)

	createOpts := users.CreateOpts{
		Password: "foobar",
		DomainID: "default",
	}

	user, err := CreateUser(t, client, &createOpts)
	th.AssertNoErr(t, err)
	defer DeleteUser(t, client, user.ID)

	tools.PrintResource(t, user)
	tools.PrintResource(t, user.Extra)

	createGroupOpts := groups.CreateOpts{
		Name:     "testgroup",
		DomainID: "default",
	}

	// Create Group in the default domain
	group, err := CreateGroup(t, client, &createGroupOpts)
	th.AssertNoErr(t, err)
	defer DeleteGroup(t, client, group.ID)

	tools.PrintResource(t, group)
	tools.PrintResource(t, group.Extra)

	err = users.AddToGroup(context.TODO(), client, group.ID, user.ID).ExtractErr()
	th.AssertNoErr(t, err)

	allGroupPages, err := users.ListGroups(client, user.ID).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allGroups, err := groups.ExtractGroups(allGroupPages)
	th.AssertNoErr(t, err)

	var found bool
	for _, g := range allGroups {
		tools.PrintResource(t, g)
		tools.PrintResource(t, g.Extra)

		if g.ID == group.ID {
			found = true
		}
	}

	th.AssertTrue(t, found)

	found = false
	allUserPages, err := users.ListInGroup(client, group.ID, nil).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allUsers, err := users.ExtractUsers(allUserPages)
	th.AssertNoErr(t, err)

	for _, u := range allUsers {
		tools.PrintResource(t, user)
		tools.PrintResource(t, user.Extra)

		if u.ID == user.ID {
			found = true
		}
	}

	th.AssertTrue(t, found)

	ok, err := users.IsMemberOfGroup(context.TODO(), client, group.ID, user.ID).Extract()
	if err != nil {
		t.Fatalf("Unable to check whether user belongs to group: %v", err)
	}
	if !ok {
		t.Fatalf("User %s is expected to be a member of group %s", user.ID, group.ID)
	}

	err = users.RemoveFromGroup(context.TODO(), client, group.ID, user.ID).ExtractErr()
	th.AssertNoErr(t, err)

	allGroupPages, err = users.ListGroups(client, user.ID).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allGroups, err = groups.ExtractGroups(allGroupPages)
	th.AssertNoErr(t, err)

	found = false
	for _, g := range allGroups {
		tools.PrintResource(t, g)
		tools.PrintResource(t, g.Extra)

		if g.ID == group.ID {
			found = true
		}
	}

	th.AssertFalse(t, found)

	found = false
	allUserPages, err = users.ListInGroup(client, group.ID, nil).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allUsers, err = users.ExtractUsers(allUserPages)
	th.AssertNoErr(t, err)

	for _, u := range allUsers {
		tools.PrintResource(t, user)
		tools.PrintResource(t, user.Extra)

		if u.ID == user.ID {
			found = true
		}
	}

	th.AssertFalse(t, found)

}

func TestUsersListProjects(t *testing.T) {
	clients.RequireAdmin(t)

	client, err := clients.NewIdentityV3Client()
	th.AssertNoErr(t, err)

	allUserPages, err := users.List(client, nil).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allUsers, err := users.ExtractUsers(allUserPages)
	th.AssertNoErr(t, err)

	user := allUsers[0]

	allProjectPages, err := users.ListProjects(client, user.ID).AllPages(context.TODO())
	th.AssertNoErr(t, err)

	allProjects, err := projects.ExtractProjects(allProjectPages)
	th.AssertNoErr(t, err)

	for _, project := range allProjects {
		tools.PrintResource(t, project)
	}
}
