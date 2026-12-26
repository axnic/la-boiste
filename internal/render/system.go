package render

import (
	"strconv"

	"la-boiste/internal/environment"
)

// usage sums one kind of thing on the Host. The fields and their order are the
// JSON output of system df.
type usage struct {
	Total       int    `json:"total"`
	InUse       int    `json:"inUse"`
	Size        string `json:"size"`
	Reclaimable string `json:"reclaimable"`

	size, reclaimable int64
}

func (s *usage) add(size int64, inUse bool) {
	s.Total++
	s.size += size

	if inUse {
		s.InUse++
	} else {
		s.reclaimable += size
	}

	s.Size, s.Reclaimable = Bytes(s.size), Bytes(s.reclaimable)
}

// systemUsage sums the images and the measured volumes.
func systemUsage(images []environment.HostImage, volumes []environment.Volume) (img, vol usage) {
	img.Size, img.Reclaimable = Bytes(0), Bytes(0)
	vol.Size, vol.Reclaimable = Bytes(0), Bytes(0)

	for _, i := range images {
		img.add(i.Bytes, i.Status == environment.HostImageCurrent)
	}

	for _, v := range volumes {
		vol.add(v.Used, v.Status == environment.VolumeInUse)
	}

	return img, vol
}

// SystemDF prints the space that la-boiste uses on the Host: the sums, then
// each volume. The volumes are measured.
func SystemDF(u *Terminal, images []environment.HostImage, volumes []environment.Volume) {
	img, vol := systemUsage(images, volumes)

	rows := [][][2]string{{{"TYPE", "1"}, {"TOTAL", "1"}, {"IN USE", "1"}, {"SIZE", "1"}, {"RECLAIMABLE", "1"}}}
	for _, r := range []struct {
		name string
		usage
	}{{"Images", img}, {"Volumes", vol}} {
		rows = append(rows, [][2]string{{r.name, ""}, {strconv.Itoa(r.Total), ""}, {strconv.Itoa(r.InUse), ""}, {r.Size, ""}, {r.Reclaimable, ""}})
	}

	u.table(rows)

	if len(volumes) == 0 {
		return
	}

	writeln(u.Out)

	rows = [][][2]string{{{"VOLUME", "1"}, {"ENVIRONMENT", "1"}, {"KIND", "1"}, {"USED", "1"}, {"CAPACITY", "1"}, {"STATUS", "1"}}}
	for _, v := range volumes {
		rows = append(rows, [][2]string{{v.ConfigName, ""}, {v.Environment, ""}, {v.Kind, ""}, {Bytes(v.Used), ""}, {capacity(v, "-"), ""}, {string(v.Status), volumeColors[v.Status]}})
	}

	u.table(rows)
}

// SystemDFJSON writes what SystemDF shows as JSON, on the standard output.
func SystemDFJSON(u *Terminal, images []environment.HostImage, volumes []environment.Volume) error {
	type item struct {
		volumeJSON

		Used string `json:"used"`
	}

	img, vol := systemUsage(images, volumes)
	items := make([]item, 0, len(volumes))

	for _, v := range volumes {
		items = append(items, item{
			volumeJSON{Name: v.Name, Environment: v.Environment, Volume: v.ConfigName, Kind: v.Kind, Size: capacity(v, ""), Status: string(v.Status)},
			Bytes(v.Used),
		})
	}

	return u.JSON(struct {
		Images  usage  `json:"images"`
		Volumes usage  `json:"volumes"`
		Items   []item `json:"volumeItems"`
	}{img, vol, items})
}
