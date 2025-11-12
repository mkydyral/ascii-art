# ASCII Art

A Go program that converts text into graphic representations using ASCII characters. The program supports multiple banner styles and handles various text inputs including special characters, newlines, and tabulations.

## Features

- **Multiple Banner Styles**: Support for `standard`, `shadow`, and `thinkertoy` fonts
- **Text Processing**: Handles newlines (`\n`), tabulations (`\t`), and special characters
- **Wrapping**: Newlines after character widths (190px limit)
- **Cross-Platform**: Handles different line endings


## Installation

1. Ensure you have Go installed (version 1.16 or higher)
2. Clone or download the project files
3. Navigate to the project directory

## Usage

### Basic Usage

go run . "Hello World" [banner_name]

## Project Structure

ascii-art/
├── main.go
├── go.mod
├── README.md
├── banners/ 
│ ├── standard.txt
│ ├── shadow.txt
│ └── thinkertoy.txt
├── helpers/
│ ├── loadbanner.go
│ ├── process.go
│ ├── print.go
│ ├── wrap.go
│ └── linecounter.go
└── test/
├── loadbanner_test.go
└── linecounter_test.go