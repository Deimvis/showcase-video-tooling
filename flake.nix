{
  description = "CLI tooling (svt) for seamless looping showcase videos and fitting them to audio tracks";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      systems = [ "aarch64-darwin" "x86_64-darwin" "aarch64-linux" "x86_64-linux" ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
      mkPackage = pkgs: pkgs.buildGoModule {
        pname = "svt";
        version = "0.1.0";
        src = ./.;
        vendorHash = pkgs.lib.fakeHash;
        subPackages = [ "cmd/svt" ];
        env.CGO_ENABLED = 0;
        nativeBuildInputs = [ pkgs.makeWrapper ];
        postInstall = ''
          wrapProgram $out/bin/svt --prefix PATH : ${pkgs.lib.makeBinPath [ pkgs.ffmpeg ]}
        '';
        meta.mainProgram = "svt";
      };
    in
    {
      packages = forAllSystems (pkgs: rec {
        svt = mkPackage pkgs;
        default = svt;
      });

      overlays.default = final: prev: {
        svt = mkPackage final;
      };

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = [ pkgs.go pkgs.ffmpeg pkgs.gotestsum ];
        };
      });

      checks = forAllSystems (pkgs: {
        unit = (mkPackage pkgs).overrideAttrs (old: {
          nativeBuildInputs = (old.nativeBuildInputs or [ ]) ++ [ pkgs.ffmpeg ];
          doCheck = true;
          checkFlags = [ "-timeout" "120s" ];
        });
      });
    };
}
