{
	"patcher" : {
		"fileversion" : 1,
		"appversion" : {
			"major" : 8,
			"minor" : 5,
			"revision" : 0,
			"architecture" : "x64",
			"modern" : 1
		},
		"rect" : [ 100.0, 100.0, 740.0, 580.0 ],
		"bglocked" : 0,
		"openinpresentation" : 0,
		"default_fontsize" : 12.0,
		"default_fontface" : 0,
		"default_fontname" : "Arial",
		"gridonopen" : 1,
		"gridsize" : [ 15.0, 15.0 ],
		"gridsnaponopen" : 1,
		"boxes" : [
			{
				"box" : {
					"id" : "obj-1",
					"maxclass" : "udpreceive",
					"numinlets" : 1,
					"numoutlets" : 1,
					"outlettype" : [ "FullPacket" ],
					"port" : 7770,
					"patching_rect" : [ 50.0, 50.0, 100.0, 30.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-2",
					"maxclass" : "newobj",
					"text" : "OSC-route /test",
					"numinlets" : 1,
					"numoutlets" : 2,
					"outlettype" : [ "", "" ],
					"patching_rect" : [ 50.0, 100.0, 100.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-3",
					"maxclass" : "newobj",
					"text" : "unpack i s f s s",
					"numinlets" : 1,
					"numoutlets" : 5,
					"outlettype" : [ "int", "", "float", "", "" ],
					"patching_rect" : [ 50.0, 150.0, 200.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-4",
					"maxclass" : "message",
					"text" : "userid: %1",
					"numinlets" : 2,
					"numoutlets" : 1,
					"outlettype" : [ "" ],
					"patching_rect" : [ 50.0, 200.0, 100.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-5",
					"maxclass" : "message",
					"text" : "param: %1",
					"numinlets" : 2,
					"numoutlets" : 1,
					"outlettype" : [ "" ],
					"patching_rect" : [ 150.0, 200.0, 100.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-6",
					"maxclass" : "message",
					"text" : "value: %.3f",
					"numinlets" : 2,
					"numoutlets" : 1,
					"outlettype" : [ "" ],
					"patching_rect" : [ 250.0, 200.0, 100.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-7",
					"maxclass" : "newobj",
					"text" : "route kvol kpanpos kgate kminfreq",
					"numinlets" : 1,
					"numoutlets" : 5,
					"outlettype" : [ "", "", "", "", "" ],
					"patching_rect" : [ 150.0, 250.0, 200.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-8",
					"maxclass" : "message",
					"text" : "kvol: %.3f",
					"numinlets" : 2,
					"numoutlets" : 1,
					"outlettype" : [ "" ],
					"patching_rect" : [ 50.0, 300.0, 100.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-9",
					"maxclass" : "message",
					"text" : "kpanpos: %.3f",
					"numinlets" : 2,
					"numoutlets" : 1,
					"outlettype" : [ "" ],
					"patching_rect" : [ 150.0, 300.0, 100.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-10",
					"maxclass" : "message",
					"text" : "kgate: %.3f",
					"numinlets" : 2,
					"numoutlets" : 1,
					"outlettype" : [ "" ],
					"patching_rect" : [ 250.0, 300.0, 100.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-11",
					"maxclass" : "message",
					"text" : "kminfreq: %.3f",
					"numinlets" : 2,
					"numoutlets" : 1,
					"outlettype" : [ "" ],
					"patching_rect" : [ 350.0, 300.0, 100.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-12",
					"maxclass" : "comment",
					"text" : "Receives OSC from Go client on port 7770",
					"numinlets" : 1,
					"numoutlets" : 0,
					"patching_rect" : [ 50.0, 20.0, 300.0, 20.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-13",
					"maxclass" : "comment",
					"text" : "Requires: CNMAT OSC externals (OSC-route)",
					"numinlets" : 1,
					"numoutlets" : 0,
					"patching_rect" : [ 50.0, 350.0, 300.0, 20.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-14",
					"maxclass" : "newobj",
					"text" : "udpsend 127.0.0.1 1337",
					"numinlets" : 1,
					"numoutlets" : 0,
					"patching_rect" : [ 50.0, 500.0, 150.0, 22.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-15",
					"maxclass" : "comment",
					"text" : "Sends OSC to Go client on port 1337",
					"numinlets" : 1,
					"numoutlets" : 0,
					"patching_rect" : [ 50.0, 480.0, 250.0, 20.0 ]
				}
			},
			{
				"box" : {
					"id" : "obj-16",
					"maxclass" : "newobj",
					"text" : "OSC-message /test ifsss",
					"numinlets" : 6,
					"numoutlets" : 1,
					"outlettype" : [ "FullPacket" ],
					"patching_rect" : [ 50.0, 450.0, 150.0, 22.0 ]
				}
			}
		],
		"lines" : [
			{
				"patchline" : {
					"destination" : [ "obj-2", 0 ],
					"source" : [ "obj-1", 0 ]
				}
			},
			{
				"patchline" : {
					"destination" : [ "obj-3", 0 ],
					"source" : [ "obj-2", 0 ]
				}
			},
			{
				"patchline" : {
					"destination" : [ "obj-4", 0 ],
					"source" : [ "obj-3", 0 ]
				}
			},
			{
				"patchline" : {
					"destination" : [ "obj-5", 0 ],
					"source" : [ "obj-3", 1 ]
				}
			},
			{
				"patchline" : {
					"destination" : [ "obj-6", 0 ],
					"source" : [ "obj-3", 2 ]
				}
			},
			{
				"patchline" : {
					"destination" : [ "obj-7", 0 ],
					"source" : [ "obj-3", 1 ]
				}
			},
			{
				"patchline" : {
					"destination" : [ "obj-8", 0 ],
					"source" : [ "obj-7", 0 ]
				}
			},
			{
				"patchline" : {
					"destination" : [ "obj-9", 0 ],
					"source" : [ "obj-7", 1 ]
				}
			},
			{
				"patchline" : {
					"destination" : [ "obj-10", 0 ],
					"source" : [ "obj-7", 2 ]
				}
			},
			{
				"patchline" : {
					"destination" : [ "obj-11", 0 ],
					"source" : [ "obj-7", 3 ]
				}
			},
			{
				"patchline" : {
					"destination" : [ "obj-14", 0 ],
					"source" : [ "obj-16", 0 ]
				}
			}
		],
		"dependency_cache" : [ ]
	}
}
