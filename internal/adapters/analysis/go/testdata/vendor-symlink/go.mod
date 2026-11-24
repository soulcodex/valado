module example.com/vendorsymlink

go 1.27.4

require example.com/dep v0.0.0

replace example.com/dep => ./vendor/dep
