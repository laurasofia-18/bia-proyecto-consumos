# Microservicio de Consumos de Energía — Bia Energy ENTREVISTA

En el siguiente README explico el funcionamiento de este microservicio desarrollado en Go 
que permite consultar los consumos de energía de los medidores de los clientes, agrupados 
por día, semana o mes. Está integrado con un mock del microservicio de direcciones que retorna 
la ubicación de cada medidor.
---
## Tecnologías utilizadas

- **Go 1.22**
- **MySQL 5.7+** (compatible con XAMPP / MariaDB)
- [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) — driver MySQL para Go
- [testify](https://github.com/stretchr/testify) — librería de assertions y mocks para tests
---

## Requisitos previos

- [Go 1.22+](https://go.dev/dl/)
- [XAMPP](https://www.apachefriends.org/) con MySQL corriendo en el puerto 3306
---

## Nota

Los endpoints funcionan localmente. Para probarlos 
debes clonar el proyecto, configurar la base de datos 
y correr el servidor.
---

## Instalación y configuración

### 1. Clonar el repositorio

```bash
git clone https://github.com/laurasofia-18/bia-consumos.git
cd bia-consumos
```

### 2. Instalar dependencias

```bash
go mod tidy
```

### 3. Configurar la base de datos

**Windows (PowerShell):**
```powershell
Get-Content migrations/001_create_consumptions.sql | C:\xampp\mysql\bin\mysql.exe -h 127.0.0.1 -P 3306 -u root
```

**Mac/Linux:**
```bash
mysql -h 127.0.0.1 -P 3306 -u root < migrations/001_create_consumptions.sql
```

### 4. Importar el CSV de datos

```powershell
C:\xampp\mysql\bin\mysql.exe -h 127.0.0.1 -P 3306 -u root bia_energy -e "LOAD DATA LOCAL INFILE 'C:/ruta/al/archivo.csv' INTO TABLE consumptions FIELDS TERMINATED BY ',' LINES TERMINATED BY '\n' (@id, @meter_id, @active_energy, @ts) SET id=@id, meter_id=@meter_id, active_energy=@active_energy, reactive_inductive=0, reactive_capacitive=0, exported=0, timestamp=LEFT(TRIM(@ts), 19);"
```

### 5. Correr el servidor

```bash
go run ./cmd/api
```

El servidor quedará corriendo en `http://localhost:8080`

---

### Consumo diario

GET http://localhost:8080/consumption?meters_ids=1&start_date=2023-06-01&end_date=2023-06-10&kind_period=daily

### Consumo semanal
GET http://localhost:8080/consumption?meters_ids=1&start_date=2023-06-01&end_date=2023-06-26&kind_period=weekly

### Consumo mensual
GET http://localhost:8080/consumption?meters_ids=1&start_date=2023-06-01&end_date=2023-07-31&kind_period=monthly

###  Múltiples medidores
GET http://localhost:8080/consumption?meters_ids=1,2,3&start_date=2023-06-01&end_date=2023-06-30&kind_period=monthly

##  Tests

```bash
go test ./internal/... -v
```

## Autora

**Laura Sofia Aguirre Urrego**  
Aprendiz SENA