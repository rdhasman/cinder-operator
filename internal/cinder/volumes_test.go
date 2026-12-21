package cinder

import (
	"testing"

	. "github.com/onsi/gomega" //revive:disable:dot-imports

	cinderv1beta1 "github.com/openstack-k8s-operators/cinder-operator/api/v1beta1"
	"github.com/openstack-k8s-operators/lib-common/modules/storage"
	corev1 "k8s.io/api/core/v1"
)

func extraMounts(volumes ...storage.Volume) []cinderv1beta1.CinderExtraVolMounts {
	return []cinderv1beta1.CinderExtraVolMounts{
		{
			VolMounts: []storage.VolMounts{
				{
					Volumes: volumes,
					Mounts:  []corev1.VolumeMount{{Name: "extra", MountPath: "/extra"}},
				},
			},
		},
	}
}

func TestGetVolumesExtraMountsWithoutSource(t *testing.T) {
	g := NewWithT(t)

	extra := extraMounts(storage.Volume{Name: "extra"})

	g.Expect(func() {
		volumes, err := GetVolumes("cinder", false, extra, CinderAPIPropagation)
		g.Expect(err).To(HaveOccurred())
		g.Expect(err.Error()).To(ContainSubstring(`"extra"`))
		g.Expect(volumes).To(BeNil())
	}).ToNot(Panic())
}

func TestGetVolumesExtraMountsWithSource(t *testing.T) {
	g := NewWithT(t)

	extra := extraMounts(storage.Volume{
		Name: "extra",
		VolumeSource: storage.VolumeSource{
			Secret: &corev1.SecretVolumeSource{SecretName: "extra-secret"},
		},
	})

	volumes, err := GetVolumes("cinder", false, extra, CinderAPIPropagation)
	g.Expect(err).ToNot(HaveOccurred())

	var found *corev1.Volume
	for i := range volumes {
		if volumes[i].Name == "extra" {
			found = &volumes[i]
		}
	}
	g.Expect(found).ToNot(BeNil())
	g.Expect(found.Secret).ToNot(BeNil())
	g.Expect(found.Secret.SecretName).To(Equal("extra-secret"))
}
