package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&GrantAdmin{},
	&ValidateCourses{},
	&ImportCourses{},
	&DownloadSpeech{},
}
