package lang

// PHP with Composer, from the apk packages of Wolfi: mise compiles PHP from
// its source, which needs a compiler and many headers in the image.
php: #Product & {
	// Hosts of "composer install": Packagist, and GitHub for the archives.
	outbounds: {"repo.packagist.org:443": true, "api.github.com:443": true, "codeload.github.com:443": true}

	// #version: a minor version of PHP in Wolfi ("8.3", "8.4"...).
	#version: *"8.4" | string

	// #extensions: the extensions to install, by name. "intl: true" installs the
	// apk package "php-<version>-intl". false or null removes one. A name that
	// Wolfi does not have fails at the build of the image.
	// In Wolfi (checked for 8.4): bcmath, ctype, curl, dom, fileinfo, gd,
	// iconv, intl, mbstring, mysqli, opcache, openssl, pcntl, pdo, pdo_mysql,
	// pdo_pgsql, pdo_sqlite, phar, posix, simplexml, sodium, xml, xmlreader,
	// xmlwriter, zip. "apk search php-8.4-" gives the others.
	// Not a package: session and tokenizer are part of "php-<version>".
	// ponytail: no check of the names, the build of the image reports them.
	#extensions: {
		[string]: bool | null
		phar:     *true | bool | null
		openssl:  *true | bool | null
		mbstring: *true | bool | null
		curl:     *true | bool | null
		iconv:    *true | bool | null
		ctype:    *true | bool | null
	}

	#packages: {
		"php-\(#version)": true
		composer:          true
		for e, on in #extensions if on == true {"php-\(#version)-\(e)": true}
	}
	#pkgEnv: COMPOSER_CACHE_DIR: "\(#pkgMount)/composer"
}
