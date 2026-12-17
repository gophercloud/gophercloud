package testing

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/groups"
	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/projects"
	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/users"
	"github.com/gophercloud/gophercloud/v2/pagination"
	th "github.com/gophercloud/gophercloud/v2/testhelper"
	"github.com/gophercloud/gophercloud/v2/testhelper/client"
)

func TestListUsers(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleListUsersSuccessfully(t, fakeServer)

	count := 0
	err := users.List(client.ServiceClient(fakeServer), nil).EachPage(context.TODO(), func(_ context.Context, page pagination.Page) (bool, error) {
		count++

		actual, err := users.ExtractUsers(page)
		th.AssertNoErr(t, err)

		th.CheckDeepEquals(t, ExpectedUsersSlice, actual)

		return true, nil
	})
	th.AssertNoErr(t, err)
	th.CheckEquals(t, 1, count)
}

func TestListUsersAllPages(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleListUsersSuccessfully(t, fakeServer)

	allPages, err := users.List(client.ServiceClient(fakeServer), nil).AllPages(context.TODO())
	th.AssertNoErr(t, err)
	actual, err := users.ExtractUsers(allPages)
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, ExpectedUsersSlice, actual)
	th.AssertEquals(t, "glance@localhost", ExpectedUsersSlice[0].Extra["email"])
	th.AssertEquals(t, "jsmith@example.com", ExpectedUsersSlice[1].Extra["email"])
}

func TestListUsersFiltersCheck(t *testing.T) {
	type test struct {
		filterName string
		wantErr    bool
	}
	tests := []test{
		{"foo__contains", false},
		{"foo", true},
		{"foo_contains", true},
		{"foo__", true},
		{"__foo", true},
	}

	var listOpts users.ListOpts
	for _, _test := range tests {
		listOpts.Filters = map[string]string{_test.filterName: "bar"}
		_, err := listOpts.ToUserListQuery()

		if !_test.wantErr {
			th.AssertNoErr(t, err)
		} else {
			switch _t := err.(type) {
			case nil:
				t.Fatal("error expected but got a nil")
			case users.InvalidListFilter:
			default:
				t.Fatalf("unexpected error type: [%T]", _t)
			}
		}
	}
}

func TestGetUser(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleGetUserSuccessfully(t, fakeServer)

	actual, err := users.Get(context.TODO(), client.ServiceClient(fakeServer), "9fe1d3").Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, SecondUser, *actual)
	th.AssertEquals(t, "jsmith@example.com", SecondUser.Extra["email"])
}

func TestCreateUser(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleCreateUserSuccessfully(t, fakeServer)

	iTrue := true
	createOpts := users.CreateOpts{
		Name:             "jsmith",
		DomainID:         "1789d1",
		Enabled:          &iTrue,
		Password:         "secretsecret",
		DefaultProjectID: "263fd9",
		Federated:        ExpectedFederated,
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

	actual, err := users.Create(context.TODO(), client.ServiceClient(fakeServer), createOpts).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, SecondUser, *actual)
}

func TestCreateNoOptionsUser(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleCreateNoOptionsUserSuccessfully(t, fakeServer)

	iTrue := true
	createOpts := users.CreateOpts{
		Name:             "jsmith",
		DomainID:         "1789d1",
		Enabled:          &iTrue,
		Password:         "secretsecret",
		DefaultProjectID: "263fd9",
		Extra: map[string]any{
			"email": "jsmith@example.com",
		},
	}

	actual, err := users.Create(context.TODO(), client.ServiceClient(fakeServer), createOpts).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, SecondUserNoOptions, *actual)
}

func TestUpdateUser(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleUpdateUserSuccessfully(t, fakeServer)

	iFalse := false
	updateOpts := users.UpdateOpts{
		Enabled:   &iFalse,
		Federated: ExpectedFederated,
		Options: map[users.Option]any{
			users.MultiFactorAuthRules: nil,
		},
		Extra: map[string]any{
			"disabled_reason": "DDOS",
		},
	}

	actual, err := users.Update(context.TODO(), client.ServiceClient(fakeServer), "9fe1d3", updateOpts).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, SecondUserUpdated, *actual)
}

func TestUserFederatedExtraBackwardsCompatibility(t *testing.T) {
	var user users.User
	err := json.Unmarshal([]byte(`{
		"id": "9fe1d3",
		"name": "jsmith",
		"federated": [
			{
				"idp_id": "efbab5a6acad4d108fec6c63d9609d83",
				"protocols": [
					{"protocol_id": "mapped", "unique_id": "test@example.com"}
				]
			}
		]
	}`), &user)
	th.AssertNoErr(t, err)

	th.CheckDeepEquals(t, ExpectedFederated, user.Federated)
	th.CheckDeepEquals(t, map[string]any{"federated": ExpectedFederatedExtra}, user.Extra)
}

func TestUserFederatedWithExplicitExtra(t *testing.T) {
	var user users.User
	err := json.Unmarshal([]byte(`{
		"id": "9fe1d3",
		"name": "jsmith",
		"extra": {"email": "jsmith@example.com"},
		"federated": [
			{
				"idp_id": "efbab5a6acad4d108fec6c63d9609d83",
				"protocols": [
					{"protocol_id": "mapped", "unique_id": "test@example.com"}
				]
			}
		]
	}`), &user)
	th.AssertNoErr(t, err)

	// An explicit "extra" key is used as-is, as before the Federated field
	// was added, so "federated" must not be copied into it.
	th.CheckDeepEquals(t, ExpectedFederated, user.Federated)
	th.CheckDeepEquals(t, map[string]any{"email": "jsmith@example.com"}, user.Extra)
}

func TestCreateUserFederatedInExtra(t *testing.T) {
	createOpts := users.CreateOpts{
		Name: "jsmith",
		Federated: []users.Federated{
			{
				IdPID: "ignored",
				Protocols: []users.FederatedProtocol{
					{ProtocolID: "ignored", UniqueID: "ignored"},
				},
			},
		},
		Extra: map[string]any{
			"federated": ExpectedFederatedExtra,
		},
	}

	actual, err := createOpts.ToUserCreateMap()
	th.AssertNoErr(t, err)

	// Setting "federated" through Extra is deprecated but still supported,
	// and takes precedence over the Federated field.
	expected := map[string]any{
		"user": map[string]any{
			"name":      "jsmith",
			"federated": ExpectedFederatedExtra,
		},
	}
	th.CheckDeepEquals(t, expected, actual)
}

func TestUpdateUserFederatedInExtra(t *testing.T) {
	updateOpts := users.UpdateOpts{
		Extra: map[string]any{
			"federated": ExpectedFederatedExtra,
		},
	}

	actual, err := updateOpts.ToUserUpdateMap()
	th.AssertNoErr(t, err)

	expected := map[string]any{
		"user": map[string]any{
			"federated": ExpectedFederatedExtra,
		},
	}
	th.CheckDeepEquals(t, expected, actual)
}

func TestChangeUserPassword(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleChangeUserPasswordSuccessfully(t, fakeServer)

	changePasswordOpts := users.ChangePasswordOpts{
		OriginalPassword: "secretsecret",
		Password:         "new_secretsecret",
	}

	res := users.ChangePassword(context.TODO(), client.ServiceClient(fakeServer), "9fe1d3", changePasswordOpts)
	th.AssertNoErr(t, res.Err)
}

func TestDeleteUser(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleDeleteUserSuccessfully(t, fakeServer)

	res := users.Delete(context.TODO(), client.ServiceClient(fakeServer), "9fe1d3")
	th.AssertNoErr(t, res.Err)
}

func TestListUserGroups(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleListUserGroupsSuccessfully(t, fakeServer)
	allPages, err := users.ListGroups(client.ServiceClient(fakeServer), "9fe1d3").AllPages(context.TODO())
	th.AssertNoErr(t, err)
	actual, err := groups.ExtractGroups(allPages)
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, ExpectedGroupsSlice, actual)
}

func TestAddToGroup(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleAddToGroupSuccessfully(t, fakeServer)
	res := users.AddToGroup(context.TODO(), client.ServiceClient(fakeServer), "ea167b", "9fe1d3")
	th.AssertNoErr(t, res.Err)
}

func TestIsMemberOfGroup(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleIsMemberOfGroupSuccessfully(t, fakeServer)
	ok, err := users.IsMemberOfGroup(context.TODO(), client.ServiceClient(fakeServer), "ea167b", "9fe1d3").Extract()
	th.AssertNoErr(t, err)
	th.AssertTrue(t, ok)
}

func TestRemoveFromGroup(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleRemoveFromGroupSuccessfully(t, fakeServer)
	res := users.RemoveFromGroup(context.TODO(), client.ServiceClient(fakeServer), "ea167b", "9fe1d3")
	th.AssertNoErr(t, res.Err)
}

func TestListUserProjects(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleListUserProjectsSuccessfully(t, fakeServer)
	allPages, err := users.ListProjects(client.ServiceClient(fakeServer), "9fe1d3").AllPages(context.TODO())
	th.AssertNoErr(t, err)
	actual, err := projects.ExtractProjects(allPages)
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, ExpectedProjectsSlice, actual)
}

func TestListInGroup(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()
	HandleListInGroupSuccessfully(t, fakeServer)

	iTrue := true
	listOpts := users.ListOpts{
		Enabled: &iTrue,
	}

	allPages, err := users.ListInGroup(client.ServiceClient(fakeServer), "ea167b", listOpts).AllPages(context.TODO())
	th.AssertNoErr(t, err)
	actual, err := users.ExtractUsers(allPages)
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, ExpectedUsersSlice, actual)
}
