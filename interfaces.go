package main

import "github.com/FalkZ/text-transform/transforms"

type File = transforms.File
type OutFile = transforms.OutFile
type FileTransformer = transforms.FileTransformer

type FileReader func(file string, out string) (File, OutFile, error)

type FileWriter func(file File, out OutFile) error
