{
  inputs = {
    nixpkgs.url = "https://channels.nixos.org/nixos-unstable/nixexprs.tar.xz";
  };

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      perSystem = f: nixpkgs.lib.genAttrs systems (system: f (import nixpkgs { inherit system; }));
    in
    {
      devShells = perSystem (pkgs: {
        default = pkgs.mkShell {
          name = "material";
          buildInputs = with pkgs; [
            go # we need go of course

            go-enum # enum generator
            gofumpt # formater
            golines # line formater
            gopls # the language server
            revive # linter
            gotestsum # test runner

            just # task runner
            just-lsp # task runner lsp
          ];
        };
      });
    };
}
