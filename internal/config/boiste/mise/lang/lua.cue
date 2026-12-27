package lang

// Lua with LuaRocks, both from the apk packages of Wolfi. The Lua is LuaJIT
// (Lua 5.1): the luarocks of Wolfi runs on it, and it cannot load the list of
// rocks of Lua 5.4.
lua: #Product & {
	// Hosts of "luarocks install": the list of rocks, and GitHub, where the
	// sources of many rocks are.
	outbounds: {"luarocks.org:443": true, "github.com:443": true, "codeload.github.com:443": true}

	#packages: {luajit: true, "luajit-dev": true, luarocks: true, gcc: true, "glibc-dev": true, make: true}

	// The luarocks of Wolfi needs two corrections: its user rock tree is in /root,
	// and it looks for the headers of Lua 5.1 where LuaJIT does not put them.
	#provision: "luarocks-config": {
		optional: true
		run: #"""
			sed -i 's|"/root/.luarocks"|home .. "/.luarocks"|' /etc/luarocks/config-5.1.lua || exit 1
			mkdir -p /usr/include/lua && ln -sfn /usr/include/luajit-2.1 /usr/include/lua/5.1
			"""#
	}

	// LuaRocks has no variable for these folders: link them.
	#runtime: _
	if #runtime != null {
		#provision: "luarocks-cache": {
			optional: true
			run: #"""
				h=/home/agent
				v=\#(#pkgMount)/lua
				mkdir -p "$h/.cache" "$v/rocks" "$v/cache" || exit 1
				chown agent:agent "$h/.cache" "$v" "$v/rocks" "$v/cache" || exit 1
				for l in .luarocks:rocks .cache/luarocks:cache; do
				  d=$h/${l%:*}
				  [ -L "$d" ] && continue
				  [ ! -d "$d" ] || rmdir "$d" || exit 1
				  ln -s "$v/${l#*:}" "$d" || exit 1
				done
				"""#
		}
	}
}
