{pkgs ? import <nixpkgs> {}}:
pkgs.mkShell {
  # 1. Loyiha uchun kerakli paketlar
  buildInputs = with pkgs; [
    # Go tili (oxirgi barqaror versiya)
    go

    # Development asboblari
    gopls # Language Server (VS Code/Neovim uchun)
    gotools # goimports, godoc va h.k.
    golangci-lint # Linter (kod sifatini tekshirish uchun)
    go-migrate # DB migratsiyalari uchun (ixtiyoriy)

    # Qo'shimcha foydali instrumentlar
    delve # Debugger
    air # Live reload (kod o'zgarganda avtomatik qayta ishga tushirish)
    sqlc
  ];

  # 2. Muhit o'zgaruvchilari (Environment Variables)
  shellHook = ''
    export GOPATH="$HOME/go"
    export GOBIN="$GOPATH/bin"
    export PATH="$GOBIN:$PATH"

    echo "--- 🐹 Golang Development Environment ---"
    go version
    echo "----------------------------------------"
  '';
}
