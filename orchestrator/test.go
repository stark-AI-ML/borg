// package main

// import (
// 	"fmt"

// 	"github.com/gordonklaus/portaudio"
// )

// func main() {
// 	portaudio.Initialize()
// 	defer portaudio.Terminate()

// 	buffer := make([]int16, 512)

// 	stream, err := portaudio.OpenDefaultStream(
// 		1,     // input channels
// 		0,     // output channels
// 		16000, // sample rate
// 		len(buffer),
// 		&buffer,
// 	)

// 	if err != nil {
// 		panic(err)
// 	}

// 	stream.Start()
// 	defer stream.Close()

// 	for {
// 		stream.Read()

// 		fmt.Println("audio samples:", len(buffer))
// 	}

// 	// for {
// 	// 	err := stream.Read()
// 	// 	if err != nil {
// 	// 		panic(err)
// 	// 	}

// 	// 	var sum int64

// 	// 	for _, sample := range buffer {
// 	// 		if sample < 0 {
// 	// 			sum -= int64(sample)
// 	// 		} else {
// 	// 			sum += int64(sample)
// 	// 		}
// 	// 	}

// 	// 	volume := sum / int64(len(buffer))

// 	// 	fmt.Println("volume:", volume)
// 	// }
// }
