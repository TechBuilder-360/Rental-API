env "local" {
  src = "ent://ent/schema"
  dev = "docker://postgres/16/dev?search_path=public"
  url = getenv("DB_URL")
  migration {
    dir = "file://ent/migrate/migrations"
  }
  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}

env "prod" {
  src = "ent://ent/schema"
  url = getenv("DB_URL")
  migration {
    dir = "file://ent/migrate/migrations"
  }
}

