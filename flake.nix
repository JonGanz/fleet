{
  # Nix packaging for fleet: builds fleet-task, fleet-run and fleet-cache.
  #   nix build .            # result/bin/{fleet-task,fleet-run,fleet-cache}
  #   nix profile install .  # install into the user profile
  description = "fleet: task, run and cache CLIs";

  # go.mod needs Go >= 1.25.4, so track unstable (override with --override-input).
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      forAll = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAll (pkgs: rec {
        fleet = pkgs.buildGoModule {
          pname = "fleet";
          # Stamped into each binary via -X main.version (same as install.sh).
          version = self.shortRev or self.dirtyShortRev or "dev";
          src = self;

          # Replace with the hash Nix prints on the first build (see
          # the build error); lib.fakeHash forces that failure.
          vendorHash = "sha256-cpZVWNgH/SoTu117Iby4QExgP0ROPzWju6A0iUkyQ1o=";

          # Build exactly the three commands under cmd/.
          subPackages = [ "cmd/fleet-task" "cmd/fleet-run" "cmd/fleet-cache" ];
          ldflags = [ "-s" "-w" "-X main.version=${self.shortRev or self.dirtyShortRev or "dev"}" ];

          # Tests may need git/tmux and a writable HOME, which the sandbox lacks.
          doCheck = false;

          # install.sh also ships the agent skill; keep it next to the binaries.
          postInstall = ''
            mkdir -p $out/share/fleet/skills
            cp -R skills/fleet $out/share/fleet/skills/fleet
          '';

          meta.mainProgram = "fleet-task";
        };
        default = fleet;
      });
    };
}
