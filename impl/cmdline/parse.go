package cmdline

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/aceeric/ociregistry/impl/config"
	"github.com/aceeric/ociregistry/impl/globals"
	"github.com/aceeric/ociregistry/impl/pullrequest"

	"github.com/urfave/cli/v3"
)

// fromCmdline will be populated - after command line parsing - with flags indicating which
// configuration settings were specified on the command line.
var fromCmdline config.FromCmdLine

// cfg has the parsed configuration - including defaults (e.g. port) if the user does not override
var cfg = config.Configuration{}

// pruneDryRun is the prune --dry-run value. It is a string flag so that both --dry-run false
// and --dry-run=false work (a bool flag only accepts the second form). The prune command parses
// it into cfg.PruneConfig.DryRun.
var pruneDryRun string

var serveSubCmdDescr = `
Runs the pull-through registry. The --preload-images arg accepts the following: the name of a
plain text file containing an image list, the name of a tarball, a directory (its files, one level
deep), a glob expression for any of the above, or all of the above comma-separated. Glob expressions
must be single-quote enclosed to prevent shell expansion. Complex example: --preload-images
'foo*.tar,myimagelist.txt,myotherlist.txt,frobozz*.tgz'

The --no-cache arg is a Go regex, and is repeatable. An image whose canonical url (e.g. docker.io/
library/hello-world:latest) matches any --no-cache regex is always pulled from the upstream. If
that pull fails, the cached copy is served. Single-quote each regex to prevent shell expansion.
Example: --no-cache ':latest$' --no-cache ':(nightly|pr-[0-9]+)$'`

var loadSubCmdDescr = `
Loads the image cache using the server as a cli. The --images arg accepts the following: the
name of a plain text file containing an image list, the name of a tarball, a directory (its files,
one level deep), a glob expression for any of the above, or all of the above comma-separated. Glob
expressionsmust be single-quote enclosed to prevent shell expansion. Complex example:

--images 'foo*.tar,myimagelist.txt,myotherlist.txt,frobozz*.tgz'`

var listSubCmdDescr = `
Lists the cache as it is on the file system. Output is compact horizontally and unsorted
Use linux tools to format and sort. E.g.:

bin/ociregistry list --header --short-digest | awk 'NR==1; NR>1 {print | "sort -k1,1n"}' | column -t`

var pruneSubCmdDescr = `
Prunes the cache on the filesystem (server should not be running). Note: --dry-run defaults
to true so specify --dry-run false to actually prune. Important: the date format must be exactly as
in the --date arg help below. As a safety, at most --count matching manifests are pruned (default 5).
A count of -1 means all. Images are pruned in url order, along with the image manifests of any image
list among them.`

var migrateSubCmdDescr = `
Migrates the cache from the pre-2.0.0 layout (manifests named by digest in the lts and img
directories) to the current layout (one file per image url in the manifests directory). The
legacy directories are not modified. A report is written to manifests/migration-report.txt.
The serve command migrates automatically; load, list and prune require a migrated cache.
Stop any server using the cache first. Exits 0 if the migration is complete (skipped files
are listed in the report), 1 if any manifest could not be written.`

// cmds is for the command line parser urfave/cli
var cmds = &cli.Command{
	Name:  "ociregistry",
	Usage: "a pull-only, pull-through, caching OCI distribution server",
	// define this or the parser terminates the program
	ExitErrHandler: func(_ context.Context, _ *cli.Command, _ error) {},
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:        "log-level",
			Value:       "error",
			Usage:       "Sets the minimum value for logging: debug, warn, info, or error",
			Destination: &cfg.LogLevel,
			Validator: func(lvl string) error {
				validValues := []string{"debug", "warn", "info", "error"}
				if !slices.Contains(validValues, strings.ToLower(lvl)) {
					return fmt.Errorf("must be one of %s", strings.Join(validValues, ", "))
				}
				return nil
			},
			Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
				fromCmdline.LogLevel = true
				return nil
			},
		},
		&cli.StringFlag{
			Name:        "config-file",
			Usage:       "A file to load configuration values from (cmdline overrides file settings)",
			Destination: &cfg.ConfigFile,
			Validator: func(path string) error {
				if fi, err := os.Stat(path); err != nil {
					return fmt.Errorf("file not found")
				} else if fi.IsDir() {
					return fmt.Errorf("not a file")
				}
				return nil
			},
			Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
				fromCmdline.ConfigFile = true
				return nil
			},
		},
		&cli.StringFlag{
			Name:        "image-path",
			Value:       "/var/lib/ociregistry",
			Usage:       "The path for the image cache",
			Destination: &cfg.ImagePath,
			Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
				fromCmdline.ImagePath = true
				return nil
			},
		},
		&cli.StringFlag{
			Name:        "log-file",
			Value:       "",
			Usage:       "log to the specified file rather than the console",
			Destination: &cfg.LogFile,
			Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
				fromCmdline.LogFile = true
				return nil
			},
		},
	},
	Commands: []*cli.Command{
		{
			Name:  "serve",
			Usage: "Runs the pull-through registry",
			// don't split slice flag values on commas: a --no-cache regex can contain one, e.g.
			// {1,3}. This must be set on the command that owns the flag; it is not inherited.
			DisableSliceFlagSeparator: true,
			Action: func(ctx context.Context, cmd *cli.Command) error {
				fromCmdline.Command = "serve"
				return nil
			},
			Description: serveSubCmdDescr[1:],
			Flags: []cli.Flag{
				// validation at point of use
				&cli.StringFlag{
					Name:        "preload-images",
					Usage:       "Preloads images from file(s) containing a list of image refs, or from tarball(s)",
					Destination: &cfg.PreloadImages,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.PreloadImages = true
						return nil
					},
				},
				&cli.IntFlag{
					Name:        "port",
					Value:       8080,
					Usage:       "The port to serve on",
					Destination: &cfg.Port,
					Action: func(ctx context.Context, cmd *cli.Command, _ int) error {
						fromCmdline.Port = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "os",
					Value:       runtime.GOOS,
					Usage:       "The operating system to pull images for",
					Destination: &cfg.Os,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.Os = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "arch",
					Value:       runtime.GOARCH,
					Usage:       "The architecture to pull images for",
					Destination: &cfg.Arch,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.Arch = true
						return nil
					},
				},
				&cli.IntFlag{
					Name:        "pull-timeout",
					Value:       60000,
					Usage:       "The max time to pull an image in milliseconds before timing out",
					Destination: &cfg.PullTimeout,
					Action: func(ctx context.Context, cmd *cli.Command, _ int) error {
						fromCmdline.PullTimeout = true
						return nil
					},
				},
				&cli.IntFlag{
					Name:        "health",
					Usage:       "Port on which the server runs a /health endpoint for liveness/readiness",
					Destination: &cfg.Health,
					Action: func(ctx context.Context, cmd *cli.Command, _ int) error {
						fromCmdline.Health = true
						return nil
					},
				},
				&cli.IntFlag{
					Name:        "metrics",
					Usage:       "Enables metrics exposition on the specified port",
					Destination: &cfg.Metrics,
					Action: func(ctx context.Context, cmd *cli.Command, _ int) error {
						fromCmdline.Metrics = true
						return nil
					},
				},
				&cli.StringSliceFlag{
					Name:        "no-cache",
					Usage:       "Always pull images whose url matches this regex from the upstream (repeatable)",
					Destination: &cfg.NoCache,
					Validator: func(patterns []string) error {
						for _, p := range patterns {
							if _, err := regexp.Compile(p); err != nil {
								return fmt.Errorf("regex %q does not compile: %s", p, err)
							}
						}
						return nil
					},
					Action: func(ctx context.Context, cmd *cli.Command, _ []string) error {
						fromCmdline.NoCache = true
						return nil
					},
				},
				&cli.BoolFlag{
					Name:        "always-pull-latest",
					Value:       false,
					Usage:       "Same as --no-cache ':latest$' (kept for compatibility)",
					Destination: &cfg.AlwaysPullLatest,
					Action: func(ctx context.Context, cmd *cli.Command, _ bool) error {
						fromCmdline.AlwaysPullLatest = true
						return nil
					},
				},
				&cli.BoolFlag{
					Name:        "hello-world",
					Value:       false,
					Usage:       "Only serves docker.io/hello-world:latest from built-in files, without pulling (testing)",
					Destination: &cfg.HelloWorld,
					Action: func(ctx context.Context, cmd *cli.Command, _ bool) error {
						fromCmdline.HelloWorld = true
						return nil
					},
				},
				&cli.BoolFlag{
					Name:        "air-gapped",
					Value:       false,
					Usage:       "Does not attempt to pull from an upstream if an un-cached image is requested",
					Destination: &cfg.AirGapped,
					Action: func(ctx context.Context, cmd *cli.Command, _ bool) error {
						fromCmdline.AirGapped = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "watch-frequency",
					Usage:       "Load new or changed --preload-images files at this interval, e.g. 30s",
					Destination: &cfg.WatchFrequency,
					Validator: func(freq string) error {
						_, err := config.ParseWatchFrequency(freq)
						return err
					},
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.WatchFrequency = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "default-ns",
					Value:       "",
					Usage:       "A default namespace if none is provided (otherwise a pull without one is an error)",
					Destination: &cfg.DefaultNs,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.DefaultNs = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "host",
					Value:       "0.0.0.0",
					Usage:       "The host to serve on",
					Destination: &cfg.Host,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.Host = true
						return nil
					},
				},
			},
		},
		{
			Name:  "load",
			Usage: "Loads the image cache using the server as a cli",
			Action: func(ctx context.Context, cmd *cli.Command) error {
				fromCmdline.Command = "load"
				return nil
			},
			Description: loadSubCmdDescr[1:],
			Flags: []cli.Flag{
				// validation at point of use
				&cli.StringFlag{
					Name:        "images",
					Usage:       "Loads images from file(s) containing a list of image refs, or from tarball(s)",
					Destination: &cfg.Images,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.Images = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "image-file",
					Usage:       "DEPRECATED (will be removed in future) use --images instead",
					Destination: &cfg.ImageFile,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.ImageFile = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "resolve-ref",
					Usage:       "Image ref to use when --images is a single-image tarball with no usable tag",
					Destination: &cfg.ResolveRef,
					Validator: func(ref string) error {
						if _, err := pullrequest.NewPullRequestFromUrl(ref); err != nil {
							return fmt.Errorf("must be a fully-qualified image ref, e.g. registry.host/repo:tag")
						}
						return nil
					},
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.ResolveRef = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "os",
					Value:       runtime.GOOS,
					Usage:       "The operating system to pull images for",
					Destination: &cfg.Os,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.Os = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "arch",
					Value:       runtime.GOARCH,
					Usage:       "The architecture to pull images for",
					Destination: &cfg.Arch,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.Arch = true
						return nil
					},
				},
				&cli.IntFlag{
					Name:        "pull-timeout",
					Value:       60000,
					Usage:       "The max time to pull an image in milliseconds before timing out",
					Destination: &cfg.PullTimeout,
					Action: func(ctx context.Context, cmd *cli.Command, _ int) error {
						fromCmdline.PullTimeout = true
						return nil
					},
				},
			},
		},
		{
			Name:  "list",
			Usage: "Lists the cache as it is on the file system",
			Action: func(ctx context.Context, cmd *cli.Command) error {
				fromCmdline.Command = "list"
				return nil
			},
			Description: listSubCmdDescr[1:],
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:        "header",
					Value:       false,
					Usage:       "Displays a header line",
					Destination: &cfg.ListConfig.Header,
					Action: func(ctx context.Context, cmd *cli.Command, _ bool) error {
						fromCmdline.ListConfig = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "pattern",
					Usage:       "List images matching the comma-separated pattern(s), e.g. '--pattern cilium,coredns'",
					Destination: &cfg.ListConfig.Expr,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.ListConfig = true
						return nil
					},
				},
				&cli.BoolFlag{
					Name:        "short-digest",
					Value:       false,
					Usage:       "Displays truncated digests to conserve horizontal space",
					Destination: &cfg.ListConfig.ShortDigest,
					Action: func(ctx context.Context, cmd *cli.Command, _ bool) error {
						fromCmdline.ListConfig = true
						return nil
					},
				},
			},
		},
		{
			Name:  "prune",
			Usage: "Prunes the cache on the filesystem",
			Action: func(ctx context.Context, cmd *cli.Command) error {
				fromCmdline.Command = "prune"
				// validated by the flag, and defaulted to "true" if not given
				cfg.PruneConfig.DryRun, _ = strconv.ParseBool(pruneDryRun)
				return nil
			},
			Description: pruneSubCmdDescr[1:],
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:        "pattern",
					Usage:       "Prune images matching the comma-separated pattern(s), e.g. '--pattern cilium,coredns'",
					Destination: &cfg.PruneConfig.Expr,
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.PruneConfig = true
						cfg.PruneConfig.Type = "pattern"
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "date",
					Usage:       "Prune images created before a UTC timestamp, e.g. '--date 2025-02-28T12:59:59Z'",
					Destination: &cfg.PruneConfig.Expr,
					Validator: func(date string) error {
						if _, err := globals.ParseTime(date); err != nil {
							return fmt.Errorf("--date %q must be UTC in the form YYYY-MM-DDTHH:MM:SSZ", date)
						}
						return nil
					},
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.PruneConfig = true
						cfg.PruneConfig.Type = "date"
						return nil
					},
				},
				&cli.IntFlag{
					Name:        "count",
					Value:       config.DefaultPruneCount,
					Usage:       "Prune at most this many matching manifests, -1 for all",
					Destination: &cfg.PruneConfig.Count,
					Validator: func(count int) error {
						if count != -1 && count < 1 {
							return fmt.Errorf("--count must be a positive number, or -1 for all")
						}
						return nil
					},
					Action: func(ctx context.Context, cmd *cli.Command, _ int) error {
						fromCmdline.PruneConfig = true
						return nil
					},
				},
				&cli.StringFlag{
					Name:        "dry-run",
					Value:       "true",
					Usage:       "true shows what would prune but does not prune, false prunes",
					Destination: &pruneDryRun,
					Validator: func(v string) error {
						if _, err := strconv.ParseBool(v); err != nil {
							return fmt.Errorf("must be true or false")
						}
						return nil
					},
					Action: func(ctx context.Context, cmd *cli.Command, _ string) error {
						fromCmdline.PruneConfig = true
						return nil
					},
				},
			},
		},
		{
			Name:  "migrate-cache",
			Usage: "Migrates the cache from the legacy layout",
			Action: func(ctx context.Context, cmd *cli.Command) error {
				fromCmdline.Command = "migrate-cache"
				return nil
			},
			Description: migrateSubCmdDescr[1:],
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:        "dry-run",
					Value:       false,
					Usage:       "Shows what would be migrated, but does not write anything",
					Destination: &cfg.MigrateConfig.DryRun,
					Action: func(ctx context.Context, cmd *cli.Command, _ bool) error {
						fromCmdline.MigrateConfig = true
						return nil
					},
				},
			},
		},
		{
			Name:  "version",
			Usage: "Displays the server version.",
			Action: func(ctx context.Context, cmd *cli.Command) error {
				fromCmdline.Command = "version"
				return nil
			},
			Description: "Displays the server version",
		},
	},
}

// Parse parses the command line. It returns the following:
//
//  1. A FromCmdLine struct which has the command to run ("serve", "list", etc.). If the command
//     is the empty string then no sub-command was specified in which case the parser auto-displays
//     help. This struct also has flags indicating which configuration values were provided by the
//     user on the command line.
//  2. A Configuration struct containing the parsed configuration values. For any configuration flag
//     in the FromCmdLine struct with a false value, the corresponding configuration value in *this*
//     struct will be the default.
//  3. An error, if the parser returned one, else nil.
func Parse() (config.FromCmdLine, config.Configuration, error) {
	if err := cmds.Run(context.Background(), os.Args); err != nil {
		return config.FromCmdLine{}, config.Configuration{}, err
	}
	return fromCmdline, cfg, nil
}

// ClearParse supports unit testing
func ClearParse() {
	fromCmdline = config.FromCmdLine{}
	cfg = config.Configuration{}
	pruneDryRun = ""
}
