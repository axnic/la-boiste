package lang

// .NET (C# and F#, the SDK holds both), with NuGet.
dotnet: #Product & {
	// Hosts of "dotnet restore": the public NuGet feed.
	outbounds: {"api.nuget.org:443": true}

	// The mise script downloads the SDK from Microsoft.
	buildOutbounds: {"mise-versions.jdx.dev:443": true, "builds.dotnet.microsoft.com:443": true, "dot.net:443": true}

	// #version: a version of the .NET SDK ("9", "10"...).
	#version:  *"10" | string
	#tools:    {dotnet: #version}
	#packages: {icu: true}
	#pkgEnv:   NUGET_PACKAGES: "\(#pkgMount)/nuget"
}
