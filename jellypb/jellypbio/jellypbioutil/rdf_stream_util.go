package jellypbioutil

import (
	"errors"
	"io"

	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
)

func CollectRdfStreamFrames(r jellypbio.RdfStreamReader) ([]*jellypb.RdfStreamFrame, error) {
	var frames []*jellypb.RdfStreamFrame

	for {
		frame, err := r.ReadFrame()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return nil, err
		}

		frames = append(frames, frame)
	}

	return frames, nil
}
