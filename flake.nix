{
  description = "Vocabulary & Idiom Capture Buffer — a keyboard-first TUI notebook for English learners";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f (import nixpkgs { inherit system; }));
      version = "0.1.0";
    in
    {
      packages = forAllSystems (
        pkgs:
        let
          vocb = pkgs.buildGoModule {
            pname = "vocb";
            inherit version;
            src = ./.;
            vendorHash = "sha256-a/IyFtOTuDDvP8aP253X3UuFTEGGq6vJbCc8hsa1ba4=";
            env.CGO_ENABLED = 0;
            ldflags = [
              "-s"
              "-w"
              "-X"
              "main.version=${version}"
            ];
            meta = {
              description = "A keyboard-first TUI notebook for capturing English vocabulary and idioms";
              homepage = "https://github.com/rigid2dvoid/vocb";
              license = pkgs.lib.licenses.gpl3Only;
              mainProgram = "vocb";
              platforms = pkgs.lib.platforms.unix;
            };
          };
        in
        {
          inherit vocb;
          default = vocb;
        }
      );

      apps = forAllSystems (pkgs: {
        default = {
          type = "app";
          program = "${self.packages.${pkgs.stdenv.hostPlatform.system}.default}/bin/vocb";
        };
      });

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = [ pkgs.go ];
        };
      });

      formatter = forAllSystems (pkgs: pkgs.nixfmt);
    };
}
