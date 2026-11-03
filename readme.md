# NAWST
## Nicey's Adequate Web Statistics Tool

A simple tool that tracks visitor numbers for my sites in a privacy friendly way.

### What is sent?

``` json
{
	"tz": "Your Timezone (used for approximate location, i.e. country)",
	"dm": "Domain you visited",
	"pt": "Page on the domain you visited"
}
```

NAWST stores no data on your local machine, although the [tracking script](https://nawst.niceygy.net/script/js) may be cached.