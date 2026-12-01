module github.com/AstroSynapseLab/sdk/mws

go 1.22.0

require github.com/AstroSynapseLab/sdk/rest v0.0.1

require github.com/AstroSynapseLab/sdk/crud v0.0.1 // indirect

replace github.com/AstroSynapseLab/sdk/rest => ../rest

replace github.com/AstroSynapseLab/sdk/crud => ../crud
