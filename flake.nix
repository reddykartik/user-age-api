{
  description = "environment setup";
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/9baa40680354f7eb5c674e43def15dd15cc95f72";
  };
  outputs = { self, nixpkgs }:
  let system = "x86_64-linux";
      pkgs = import nixpkgs { inherit system; };
  in {
    devShells.${system}.default = pkgs.mkShell {
      packages = with pkgs; [
        go sqlc postgresql golangci-lint goose docker
      ];
    };
  };
}

