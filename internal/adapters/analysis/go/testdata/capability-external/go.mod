module example.com/external

go 1.27.4

require example.com/lib v0.0.0

replace example.com/lib => ./vendor/lib
