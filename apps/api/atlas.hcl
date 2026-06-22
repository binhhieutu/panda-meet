data "external_schema" "ent" {
  program = [
    "go",
    "run",
    "-mod=readonly",
    "entgo.io/ent/cmd/ent",
    "schema",
    "--dialect",
    "postgres",
    "--version",
    "16",
    "./ent/schema",
  ]
}

env "local" {
  src = data.external_schema.ent.url
  dev = "docker://postgres/16/panda_meet_dev"
  migration {
    dir = "file://ent/migrate/migrations"
  }
  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}
