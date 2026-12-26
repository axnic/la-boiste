package render

import "la-boiste/internal/environment"

// volumeColors is the colour of each status in the table of the volumes.
var volumeColors = map[environment.VolumeStatus]string{
	environment.VolumeInUse:      "32",
	environment.VolumeUndeclared: "33",
	environment.VolumeOrphan:     "33",
}

// capacity is the size of a disk, or none: msb knows no size for a dir.
func capacity(v environment.Volume, none string) string {
	if v.Capacity == 0 {
		return none
	}

	return Bytes(v.Capacity)
}

// Volumes prints the volumes of the Host as a table: name, environment, kind,
// size (the capacity of a disk), status.
func Volumes(u *Terminal, volumes []environment.Volume) {
	rows := [][][2]string{{{"VOLUME", "1"}, {"ENVIRONMENT", "1"}, {"KIND", "1"}, {"SIZE", "1"}, {"STATUS", "1"}}}
	for _, v := range volumes {
		rows = append(rows, [][2]string{{v.ConfigName, ""}, {v.Environment, ""}, {v.Kind, ""}, {capacity(v, "-"), ""}, {string(v.Status), volumeColors[v.Status]}})
	}

	u.table(rows)
}

// volumeJSON is a volume in the JSON output of volume ls: its size is in
// words, as for an image. The fields and their order are the output.
type volumeJSON struct {
	Name        string `json:"name"`
	Environment string `json:"environment"`
	Volume      string `json:"volume"` // its name in the configuration
	Kind        string `json:"kind"`
	Size        string `json:"size"` // the capacity of a disk, "" for a dir
	Status      string `json:"status"`
}

// VolumesJSON writes the volumes of the environments as JSON, on the
// standard output.
func VolumesJSON(u *Terminal, volumes []environment.Volume) error {
	out := make([]volumeJSON, 0, len(volumes))
	for _, v := range volumes {
		out = append(out, volumeJSON{Name: v.Name, Environment: v.Environment, Volume: v.ConfigName, Kind: v.Kind, Size: capacity(v, ""), Status: string(v.Status)})
	}

	return u.JSON(out)
}

// imageColors is the colour of each status in the table of the images.
var imageColors = map[environment.HostImageStatus]string{
	environment.HostImageCurrent:  "32",
	environment.HostImageReplaced: "33",
	environment.HostImageOrphan:   "33",
}

// Images prints the images that la-boiste built as a table: reference,
// environment, kind, size, status.
func Images(u *Terminal, images []environment.HostImage) {
	rows := [][][2]string{{{"IMAGE", "1"}, {"ENVIRONMENT", "1"}, {"KIND", "1"}, {"SIZE", "1"}, {"STATUS", "1"}}}
	for _, i := range images {
		rows = append(rows, [][2]string{{i.Ref, ""}, {i.Environment, ""}, {i.Kind, ""}, {Bytes(i.Bytes), ""}, {string(i.Status), imageColors[i.Status]}})
	}

	u.table(rows)
}

// imageJSON is an image in the JSON output of image ls: its size is in words.
// The fields and their order are the output.
type imageJSON struct {
	Ref         string `json:"image"`
	Environment string `json:"environment"`
	Kind        string `json:"kind"` // sandbox or mcp-<server>
	Hash        string `json:"hash"`
	Size        string `json:"size"`
	Status      string `json:"status"`
}

// ImagesJSON writes the images that la-boiste built as JSON, on the standard
// output.
func ImagesJSON(u *Terminal, images []environment.HostImage) error {
	out := make([]imageJSON, 0, len(images))
	for _, i := range images {
		out = append(out, imageJSON{Ref: i.Ref, Environment: i.Environment, Kind: i.Kind, Hash: i.Hash, Size: Bytes(i.Bytes), Status: string(i.Status)})
	}

	return u.JSON(out)
}

// Reclaimed prints the space that a removal freed.
func Reclaimed(u *Terminal, total int64) {
	writef(u.Out, "\n%s %s\n", u.Pen.Bold("Total reclaimed space:"), Bytes(total))
}
