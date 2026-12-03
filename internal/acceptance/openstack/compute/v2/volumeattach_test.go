//go:build acceptance || compute || volumeattach

package v2

import (
	"context"
	"testing"

	"github.com/gophercloud/gophercloud/v2/internal/acceptance/clients"
	bs "github.com/gophercloud/gophercloud/v2/internal/acceptance/openstack/blockstorage/v2"
	"github.com/gophercloud/gophercloud/v2/internal/acceptance/tools"
	"github.com/gophercloud/gophercloud/v2/openstack/blockstorage/v3/volumes"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/volumeattach"
	th "github.com/gophercloud/gophercloud/v2/testhelper"
)

func TestVolumeAttachAttachment(t *testing.T) {
	clients.RequireLong(t)

	client, err := clients.NewComputeV2Client()
	th.AssertNoErr(t, err)

	blockClient, err := clients.NewBlockStorageV3Client()
	th.AssertNoErr(t, err)

	server, err := CreateServer(t, client)
	th.AssertNoErr(t, err)
	defer DeleteServer(t, client, server)

	volume, err := bs.CreateVolume(t, blockClient)
	th.AssertNoErr(t, err)
	defer bs.DeleteVolume(t, blockClient, volume)

	client.Microversion = "2.79"
	volumeAttachment, err := CreateVolumeAttachment(t, client, blockClient, server, volume)
	th.AssertNoErr(t, err)
	defer DeleteVolumeAttachment(t, client, blockClient, server, volumeAttachment)

	tools.PrintResource(t, volumeAttachment)

	th.AssertEquals(t, server.ID, volumeAttachment.ServerID)
}

func TestVolumeAttachAttachmentAfter289(t *testing.T) {
	clients.RequireLong(t)

	client, err := clients.NewComputeV2Client()
	th.AssertNoErr(t, err)

	blockClient, err := clients.NewBlockStorageV3Client()
	th.AssertNoErr(t, err)

	server, err := CreateServer(t, client)
	th.AssertNoErr(t, err)
	defer DeleteServer(t, client, server)

	volume, err := bs.CreateVolume(t, blockClient)
	th.AssertNoErr(t, err)
	defer bs.DeleteVolume(t, blockClient, volume)

	client.Microversion = "2.89"
	volumeAttachment, err := CreateVolumeAttachment(t, client, blockClient, server, volume)
	th.AssertNoErr(t, err)
	defer DeleteVolumeAttachment(t, client, blockClient, server, volumeAttachment)

	// Cinder is the source of truth for the attachment ID.
	attachedVolume, err := volumes.Get(context.TODO(), blockClient, volume.ID).Extract()
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, len(attachedVolume.Attachments))
	attachmentID := attachedVolume.Attachments[0].AttachmentID

	// Starting with 2.89, Get returns attachment_id and bdm_uuid instead of id.
	attachment, err := volumeattach.Get(context.TODO(), client, server.ID, volume.ID).Extract()
	th.AssertNoErr(t, err)
	tools.PrintResource(t, attachment)

	th.AssertEquals(t, "", attachment.ID)
	th.AssertEquals(t, volume.ID, attachment.VolumeID)
	th.AssertEquals(t, server.ID, attachment.ServerID)
	th.AssertTrue(t, attachment.AttachmentID != nil)
	th.AssertEquals(t, attachmentID, *attachment.AttachmentID)
	th.AssertTrue(t, attachment.BDMUUID != nil && *attachment.BDMUUID != "")

	// List must return the same attachment as Get.
	allPages, err := volumeattach.List(client, server.ID).AllPages(context.TODO())
	th.AssertNoErr(t, err)
	attachments, err := volumeattach.ExtractVolumeAttachments(allPages)
	th.AssertNoErr(t, err)
	th.AssertDeepEquals(t, []volumeattach.VolumeAttachment{*attachment}, attachments)
}
