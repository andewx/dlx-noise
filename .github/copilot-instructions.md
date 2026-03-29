### Copilot Instructions

**Overview**

DLX-Noise is a golang command line noise generation tool designed for simple interactive command line use. We generate 2D noise images from user specified parameters and save them as PNG files. The tool supports various noise types, including Perlin, Simplex, and Worley noise, allowing users to create a wide range of textures and patterns.


## Tasks

1. **Noise Generation**: Implement algorithms for generating different types of noise (Perlin, Simplex, Worley) based on user input parameters such as frequency, amplitude, and octaves.
2. **Command Line Interface**: Design a user-friendly command line interface that allows users to specify noise parameters, select noise types, and choose output file names and formats.
3. **Image Saving**: Implement functionality to save the generated noise images as PNG files, ensuring that the output is of high quality and correctly formatted.
4. **Performance Optimization**: Optimize the noise generation algorithms for performance, especially when generating large images or using high octaves.
5. **Documentation**: Provide clear documentation and usage instructions for the tool, including examples of how to generate


## Requirements

1. The tool must be implemented in Go and should be executable from the command line.
2. The tool should support at least three types of noise: Perlin, Simplex, and Worley.
3. Users should be able to specify parameters such as frequency, amplitude, octaves, and output file name through command line arguments.
4. The generated noise images should be saved in PNG format and should be of high quality.
5. The tool should handle errors gracefully, providing informative messages to the user when invalid parameters are provided or when issues arise during noise generation or image saving
6. This tool should be able to output specific types of images like normal maps, height maps, and alpha maps based on user input. 
7. For normal maps choose a noise scheme that primarily generates a noise 3 vector with the major weighted axis in the Z direction blue channel.
8. For height maps choose a noise scheme that primarily generates a noise 1 vector with the major weighted axis in the Z direction grayscale channel.
9. For alpha maps choose a noise scheme that primarily generates a noise 1 vector with the major weighted axis in the Z direction alpha channel.
10. The tool should be designed with extensibility in mind, allowing for the easy addition of new noise types and output formats in the future.