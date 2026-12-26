// skulkr's config for perch: README.md in the skulkr checkout says what each setting does.
export default {
  name: 'perch',

  partition: {
    roots: ['cmd', 'internal'],
    extensions: ['go', 'swift', 'css', 'html'],
    // backend.go is a 17-line interface, too small to be an area.
    exclude: [/^internal\/backend\/backend\.go$/, /_test\.go$/, /(^|\/)testdata\//],
    // Areas follow directories. Keep each directory one topic and under maxLines times tolerance: past that,
    // skulkr cuts it in filename order, so split the directory instead.
    maxFiles: 15,
    maxLines: 1000,
    tolerance: 1.25,
    // A directory of one file is a topic of its own here (schema, shape, project), not a part of `internal`.
    minFiles: 1,
    // `internal/spec/menu` → `spec.menu`; `internal/backend/swiftappkit/runtime/icon` → `swift.runtime.icon`.
    areaId: (dir) =>
      dir
        .replace(/^internal\/backend\/swiftappkit\/swift$/, 'swift.code')
        .replace(/^internal\/backend\/swiftappkit/, 'swift')
        .replace(/^internal\//, '')
        .replace(/\//g, '.'),
  },

  // How a batch of fixes is tested before main moves: the whole suite, on the fleet (.onto/tests).
  gate: { name: 'test', command: ['onto', 'test'] },

  checks: {
    test: 'go test <package> -run <test>',
    typecheck: 'go vet ./...',
    lint: 'gofmt -l cmd internal',
    tally: {
      test: String.raw`\bgo test\b.*?\s(\./[\w./-]+)`,
      testPath: String.raw`_test\.go$`,
      lint: String.raw`\bgofmt -l\b`,
      final: String.raw`\bgo vet \./\.\.\.`,
    },
    // skulkr runs this itself over each fixer's commits, rather than taking the fixer's word for it. These packages
    // need no Swift toolchain, so it takes seconds; the gate runs the ones that do.
    verify: {
      command:
        'go vet ./... && go test ./internal/spec/... ./internal/celswift ./internal/schema ./internal/shape ./internal/project ./cmd/perch',
      timeoutMin: 10,
    },
  },

  rules: {
    reviewer: [
      'Read README.md and docs/schema.md first: docs/schema.md is what a menubar.yaml may say, and an emitted app that',
      'disagrees with it is a defect. perch parses (`internal/spec`), lowers expressions (`internal/celswift`), and emits',
      'Swift (`internal/backend/swiftappkit`) that runs on the files under its `runtime/`, so check a claim about one',
      'stage against the next. A bad spec must be an error when perch builds, never a widget that shows nothing.',
    ].join(' '),
    fixer: [
      'A key added to or removed from the parser changes `internal/schema/schema.go` and docs/schema.md with it.',
      'Golden files under `testdata/` change only where the fix changes what perch emits.',
      "Mike is using this Mac's screen. Never set PERCH_WINDOW_TESTS or run a built menu-bar app on it: `onto test` runs the tests",
      'that open windows, on a node.',
      'A probe you write that starts an app does so only where no node can answer the question: it calls',
      '`setActivationPolicy(.accessory)` so it has no Dock icon, never takes focus, exits by itself within seconds, and is run by a',
      'script that kills it in an EXIT trap. Before you finish, check with `pgrep` that nothing you started is still running.',
    ].join(' '),
  },

  record: {
    dir: '.skulkr',
    trailer: 'Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>',
  },

  setup: { install: null },

  // Model jobs run on this machine; only the gate goes to the fleet.
  runner: 'local',

  claude: {
    configDir: '~/.claude-msb',
  },

  // List-price dollars: each job's ceiling, and one run's cap.
  areasPerRound: 4,
  budget: { review: 8, match: 1, fix: 15, capUsd: 40 },
};
