#!/usr/bin/env python3
"""Materializa casos sintéticos del laboratorio Java de IVA fuera del repositorio."""
import argparse
import json
import hashlib
from decimal import Decimal
from pathlib import Path


def casos(modelo):
    contacto = dict(telefono_textoTelefono="944000000", correo_textoEmail="ana@example.invalid", actividad_seccion="1", actividad_epigrafe="161410", actividad_denominacionC="ACTIVIDAD SINTETICA")
    if modelo == "303":
        base = dict(comun_porBiz="100.000", comun_rgBi21="1000.00", comun_rgCt21="210.00", comun_totCt="210.00", comun_idDif="210.00", comun_cuotaBiz="210.00", especifica_sinAct="false", especifica_resultado="210.00", especifica_total="210.00", especifica_ingresar="210.00")
        deduccion = dict(comun_idOi="50.00", comun_idTot="50.00", comun_idDif="160.00", comun_cuotaBiz="160.00", especifica_resultado="160.00", especifica_total="160.00", especifica_ingresar="160.00")
        deduccion.update(especifica_iaBcBi21="500.00", especifica_iaBcCs21="105.00", especifica_iaBcCd21="50.00", especifica_iaBcBiTot="500.00", especifica_iaBcCsTot="105.00", especifica_iaBcCdTot="50.00", especifica_iaTotBi="500.00", especifica_iaTotCs="105.00", especifica_iaTotCd="50.00")
        return [
            ("interior", "C", base),
            ("contacto-actividad", "C", {**base, **contacto}),
            ("prorrata", "C", {**base, "especifica_porcentaje": "34.567", "especifica_porProrr": "34"}),
            ("interior-euskera", "E", base),
            ("colectivo", "C", base),
            ("mensual-enero", "C", {**base, "cabecera_idPeriodo": "1M"}),
            ("mensual-febrero-44", "C", {**base, "cabecera_idPeriodo": "2M", "especifica_pagoHidrocarburos": "5.00", "especifica_resultado": "205.00", "especifica_total": "205.00", "especifica_ingresar": "205.00"}),
            ("deducible", "C", {**base, **deduccion}),
            ("compensacion-previa", "C", {**base, "comun_cuotaComp": "20.00", "especifica_resultado": "190.00", "especifica_total": "190.00", "especifica_ingresar": "190.00"}),
            ("resultado-negativo", "C", {**base, "comun_cuotaComp": "500.00", "especifica_resultado": "-290.00", "especifica_total": "0.00", "especifica_ingresar": "0.00", "especifica_compensar": "290.00"}),
            ("resultado-cero", "C", {**base, "comun_cuotaComp": "210.00", "especifica_resultado": "0.00", "especifica_total": "0.00", "especifica_ingresar": "0.00"}),
            ("sin-actividad", "C", {"comun_porBiz": "100.000", "especifica_sinAct": "true"}),
        ]
    base = {"comun_porBiz": "100.000", "especifica_porTot": "100.000", "especifica_sinAct": "true"}
    interior = {**base, "especifica_sinAct": "false", "comun_rgBi21": "1000.00", "comun_rgCt21": "210.00", "comun_totCt": "210.00", "comun_idDif": "210.00", "comun_cuotaBiz": "210.00", "especifica_ctaDif": "210.00", "especifica_res": "210.00", "especifica_aIng": "210.00", "especifica_totDt": "210.00", "especifica_volOperBi": "1000.00", "especifica_volOperTt": "1000.00"}
    contacto_prorrata = {**interior, **contacto, "prorrata1_cnae": "108", "prorrata1_impTot": "100.00", "prorrata1_impDed": "100.00", "prorrata1_tipo": "G", "prorrata1_porc": "100", "prorrata1_actividad": "ACTIVIDAD SINTETICA", "especifica_prGnal": "true", "especifica_porProrrEnt": "100"}
    return [("contacto-prorrata", "C", contacto_prorrata), ("sin-actividad", "C", base), ("sin-actividad-euskera", "E", base), ("interior", "C", interior), ("interior-euskera", "E", interior), ("colectivo", "C", interior), ("prorrata-conflicto", "C", {**interior, "especifica_porcentaje": "34.567", "especifica_porProrrEnt": "35"}), ("prorrata-solo-porcentaje", "C", {**interior, "especifica_porcentaje": "34.567"}), ("resultado-negativo", "C", {**interior, "comun_cuotaComp": "500.00", "especifica_ctaDif": "-290.00", "especifica_res": "-290.00", "especifica_aComp": "290.00", "especifica_aIng": "0.00", "especifica_totDt": "0.00"})]


def casos_pago(modelo):
    originales = casos(modelo)
    base = next(datos for nombre, _, datos in originales if nombre == "interior")
    negativo = next(datos for nombre, _, datos in originales if nombre == "resultado-negativo")
    banco = dict(presentacion_ibanPais="ES", presentacion_ibanDC="91", presentacion_entidad="2100", presentacion_sucursal="0418", presentacion_dc="45", presentacion_numCuenta="0200051332")
    if modelo == "303":
        devolucion = {**negativo, "especifica_compensar": "0.00", "especifica_devolver": "290.00", "especifica_aDevolver": "true", "cabecera_idPeriodo": "1M", "iva_registroDevolucionMensual": "true"}
    else:
        devolucion = {**negativo, "especifica_aComp": "0.00", "especifica_aDev": "290.00", "especifica_ADevolver": "true"}
    if modelo == "390":
        inicial = next(datos for nombre, _, datos in originales if nombre == "contacto-prorrata")
        for cantidad in (8, 9):
            extendido = dict(inicial)
            for i in range(2, cantidad + 1):
                for clave, valor in inicial.items():
                    if clave.startswith("prorrata1_"):
                        extendido[clave.replace("prorrata1_", f"prorrata{i}_")] = valor + f" {i}" if clave.endswith("_actividad") else valor
            originales.append((f"prorratas-{cantidad}", "C", extendido))
    originales.extend([("colectivo-51", "C", base), ("colectivo-euskera", "E", base), ("colectivo-complementaria", "C", {**base, "especifica_autComp": "true"})])
    ejercicio = "2026" if modelo == "303" else "2025"
    mes = "01" if modelo == "303" else "06"
    originales.append(("concursal", "C", {**base, "iva_concursoAcreedores": "true", "iva_fechaAuto": f"16/{mes}/{ejercicio}", "comun_fecIni": f"01/01/{ejercicio}", "comun_fecFin": f"15/{mes}/{ejercicio}"}))
    return originales + [("domiciliacion", "C", {**base, **banco}), ("devolucion-cuenta", "C", {**devolucion, **banco}), ("compensacion-cuenta", "C", {**negativo, **banco}), ("campos-plataforma", "C", {**base, "presentacion_aplazamiento": "S", "presentacion_deuda": "210.00"}), ("colectivo-domiciliacion", "C", {**base, **banco})]


def adaptar_sede(modelo, origen, salida):
    esquema = json.loads((Path(__file__).resolve().parents[2] / "modelos/internal/datosiva/esquema.json").read_text())[modelo]
    partidas = {p["PARTIDA"]: p for p in esquema["partidas"]}
    datos = {"especifica.sinAct": "false"}
    prefijos = {"DeclaracionModelo": "comun", "DeclaracionModelo" + modelo: "especifica", "DatosEspecificosDeclaracionIVA": "iva"}
    original = origen.read_bytes()
    lineas = original.decode("latin1").splitlines()
    periodo = lineas[0][10:35].strip()
    periodos = dict(zip("EFMBYJULSOND", (f"{i}M" for i in range(1, 13))))
    datos["cabecera.idPeriodo"] = periodos.get(periodo, "0A" if periodo == "0" else periodo + "T")
    actividad = lineas[2]
    datos.update({"actividad.seccion": actividad[4:5], "actividad.epigrafe": actividad[4:11].strip(), "actividad.denominacionC": actividad[11:].strip()})
    facturas = {"E": 0, "R": 0}
    prorratas = 0
    for linea in lineas[3:]:
        if linea.startswith("P00"):
            numero = int(linea[5:9])
            p = partidas.get(numero)
            if p is None or p["OBJETO"] not in prefijos:
                raise ValueError(f"Partida {numero} sin correspondencia en {modelo}")
            clave = prefijos[p["OBJETO"]] + "." + p["PROPIEDAD"]
            tipo, valor = linea[3:5], linea[9:].strip()
            if p["TIPO_DATO"] == "BOOLEAN":
                if valor not in ("X", "S", "N"):
                    raise ValueError(f"Marca desconocida: {linea}")
                valor = "true" if valor in ("X", "S") else "false"
            elif tipo == "IM":
                valor = format(Decimal(valor) / 100, ".2f")
            elif tipo not in ("P2", "P3", "TX"):
                raise ValueError(f"Tipo no representado: {linea}")
            datos[clave] = valor
            if modelo == "390" and numero == 195:
                if Decimal(valor) != Decimal(valor).to_integral_value():
                    raise ValueError("Porcentaje persistido 390 no integral")
                datos["especifica.porProrrEnt"] = str(int(Decimal(valor)))
        elif linea.startswith("F01"):
            clase = linea[3]
            facturas[clase] += 1
            prefijo = "emi" if clase == "E" else "rec"
            indice = f"{facturas[clase]:02d}"
            datos[f"facturas.{prefijo}Serie{indice}"] = linea[4:12].strip()
            datos[f"facturas.{prefijo}Inicio{indice}"] = str(int(linea[12:21]))
            datos[f"facturas.{prefijo}Fin{indice}"] = str(int(linea[21:30]))
        elif linea.startswith("T01"):
            prorratas += 1
            prefijo = f"prorrata{prorratas}."
            datos.update({prefijo + "cnae": linea[3:10].strip(), prefijo + "impTot": format(Decimal(linea[10:25]) / 100, ".2f"), prefijo + "impDed": format(Decimal(linea[25:40]) / 100, ".2f"), prefijo + "tipo": linea[40], prefijo + "porc": str(int(linea[41:44])), prefijo + "actividad": linea[44:].strip()})
        else:
            raise ValueError(f"Registro no representado: {linea}")
    salida.mkdir(parents=True, exist_ok=True)
    (salida / "entrada.properties").write_text("".join(f"{k}={v}\n" for k, v in sorted(datos.items())), encoding="utf-8")
    for marca in ("telematico", "sin-borrador"):
        (salida / marca).touch()
    adaptacion = {"origen": str(origen), "sha256": hashlib.sha256(original).hexdigest(), "ejercicio_origen": lineas[0][6:10], "ejercicio_destino": 2026 if modelo == "303" else 2025, "cambios": ["Ejercicio sustituido por el del módulo fijado", "Identidad sustituida por ANA PRUEBA GOMEZ / 00000000T", "Ausencia de marca sin actividad trasladada como false", "Marcas S/X y N trasladadas a booleanos públicos", "Porcentaje 390/195 también asignado a porProrrEnt, campo persistido del que se recupera porcentaje"], "cifras": "Se conservan todas las cifras y ausencias del ejemplo; no se añaden totales ni se recalcula", "facturas": facturas, "prorratas": prorratas}
    if modelo == "303":
        adaptacion["cambios"] = [c for c in adaptacion["cambios"] if not c.startswith("Porcentaje 390/195")]
    (salida / "adaptacion-sede.json").write_text(json.dumps(adaptacion, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("modelo", choices=("303", "390"))
    parser.add_argument("salida", type=Path)
    parser.add_argument("--sede", type=Path)
    args = parser.parse_args()
    if args.sede:
        adaptar_sede(args.modelo, args.sede, args.salida)
        return
    registro = []
    for nombre, idioma, datos in casos_pago(args.modelo):
        carpeta = args.salida / nombre
        carpeta.mkdir(parents=True, exist_ok=True)
        (carpeta / "entrada.properties").write_text("".join(f"{clave.replace('_', '.', 1)}={valor}\n" for clave, valor in sorted(datos.items())), encoding="utf-8")
        if nombre.startswith("colectivo"):
            segunda = {**datos, "declarante_nif": "12345678Z", "cabecera_nifDeclarante": "12345678Z", "declarante_nombre": "BEATRIZ"}
            if nombre == "colectivo-domiciliacion":
                segunda = {k: v for k, v in segunda.items() if not k.startswith("presentacion_")}
            (carpeta / "entrada2.properties").write_text("".join(f"{clave.replace('_', '.', 1)}={valor}\n" for clave, valor in sorted(segunda.items())), encoding="utf-8")
        if nombre == "colectivo-51":
            for numero in range(2, 52):
                nif = f"{numero:08d}" + "TRWAGMYFPDXBNJZSQVHLCKE"[numero % 23]
                adicional = {**datos, "declarante_nif": nif, "cabecera_nifDeclarante": nif, "declarante_nombre": f"ANA {numero}"}
                (carpeta / f"entrada{numero}.properties").write_text("".join(f"{clave.replace('_', '.', 1)}={valor}\n" for clave, valor in sorted(adicional.items())), encoding="utf-8")
        for marca in ("telematico", "sin-borrador"):
            (carpeta / marca).touch()
        if idioma == "E":
            (carpeta / "euskera").touch()
        registro.append({"nombre": nombre, "modelo": args.modelo, "idioma": idioma, "entrada": datos})
    origen = Path(__file__).resolve().parents[2] / f"modelos/modelo{args.modelo}/testdata/sede/modelo{args.modelo}-oficial-2022.txt"
    nombre = "sede-preparado" if args.modelo == "303" else "sede-adaptado"
    adaptar_sede(args.modelo, origen, args.salida / nombre)
    if args.modelo == "303":
        (args.salida / nombre / "preparar").touch()
        adaptacion = args.salida / nombre / "adaptacion-sede.json"
        metadata = json.loads(adaptacion.read_text())
        metadata["cifras"] = "Cifras originales conservadas; preparación añade totales derivados"
        metadata["preparacion"] = "Se calculan los totales derivados con las clases públicas originales Java y Preparar de Go; las cuotas individuales se conservan"
        adaptacion.write_text(json.dumps(metadata, ensure_ascii=False, indent=2) + "\n")
        adaptar_sede(args.modelo, origen, args.salida / "sede-sin-preparar")
        (args.salida / "sede-sin-preparar" / "errores-esperados.txt").write_text("230.GRV PARTIDA: 23 Reg: 1\n236.GRV PARTIDA: 30 Reg: 1\n125.GRV\n")
        (args.salida / "rechazos.txt").write_text("sede-sin-preparar\n")
    registro.append({"nombre": nombre, "modelo": args.modelo, "idioma": "C", "origen": str(origen)})
    rechazos = ["sede-sin-preparar"] if args.modelo == "303" else []
    for nombre, fuente, errores in [
        ("iban-invalido", "domiciliacion", ["025.GRV COD_IBAN Reg: 1", "125.GRV"]),
        ("devolucion-sin-cuenta", "devolucion-cuenta", ["412.GRV", "125.GRV"]),
        ("papel-oficial", "interior", ["570.GRV EJERCICIO Reg: 1" if args.modelo == "303" else "570.GRV  Reg: 1", "125.GRV"]),
    ]:
        carpeta = args.salida / nombre
        carpeta.mkdir(exist_ok=True)
        entrada = (args.salida / fuente / "entrada.properties").read_text()
        if nombre == "iban-invalido":
            entrada = entrada.replace("presentacion.ibanDC=91", "presentacion.ibanDC=92")
        if nombre == "devolucion-sin-cuenta":
            entrada = "\n".join(linea for linea in entrada.splitlines() if not linea.startswith("presentacion.")) + "\n"
        (carpeta / "entrada.properties").write_text(entrada)
        (carpeta / "sin-borrador").touch()
        if nombre != "papel-oficial":
            (carpeta / "telematico").touch()
        (carpeta / "errores-esperados.txt").write_text("\n".join(errores) + "\n")
        rechazos.append(nombre)
    for nombre, cambios, codigo in [
        ("nif-invalido", {"declarante.nif": "00000000R", "cabecera.nifDeclarante": "00000000R"}, "010.GRV NIF Reg: 1"),
        ("nif-vacio", {"declarante.nif": "", "cabecera.nifDeclarante": ""}, "095.GRV NIF Reg: 1"),
        ("nombre-vacio", {"declarante.nombre": "", "declarante.apellido1": "", "declarante.apellido2": ""}, "095.GRV NOMBRE Reg: 1"),
        ("nombre-incompleto", {"declarante.nombre": "ANA", "declarante.apellido1": "", "declarante.apellido2": ""}, "012.GRV NOMBRE Reg: 1"),
        ("nombre-extranjero-incompleto", {"declarante.nif": "X0000000T", "cabecera.nifDeclarante": "X0000000T", "declarante.nombre": "ANA", "declarante.apellido1": "", "declarante.apellido2": ""}, "013.GRV NOMBRE Reg: 1"),
        ("actividad-no-numerica", {"actividad.seccion": "1", "actividad.epigrafe": "ABCDEF", "actividad.denominacionC": "ACTIVIDAD SINTETICA"}, "028.GRV ACT_EPI Reg: 1"),
        ("actividad-seccion-invalida", {"actividad.seccion": "1", "actividad.epigrafe": "561410", "actividad.denominacionC": "ACTIVIDAD SINTETICA"}, "132.GRV ACT_EPI Reg: 1"),
        ("actividad-juridica-profesional", {"declarante.nif": "A00000000", "cabecera.nifDeclarante": "A00000000", "actividad.seccion": "2", "actividad.epigrafe": "261410", "actividad.denominacionC": "ACTIVIDAD SINTETICA"}, "571.GRV ACT_EPI Reg: 1"),
    ]:
        carpeta = args.salida / nombre
        carpeta.mkdir(exist_ok=True)
        entrada = (args.salida / "interior" / "entrada.properties").read_text()
        entrada += "".join(f"{k}={v}\n" for k, v in cambios.items())
        (carpeta / "entrada.properties").write_text(entrada)
        (carpeta / "sin-borrador").touch()
        (carpeta / "telematico").touch()
        (carpeta / "errores-esperados.txt").write_text(codigo + "\n125.GRV\n")
        if args.modelo == "390" and nombre == "nif-vacio":
            (carpeta / "excepcion-esperada.txt").write_text("java.lang.NullPointerException\nnet.bizkaia.yb25bezd.impresion.ModuloImpresionModelo.mapearProrratas\n")
        rechazos.append(nombre)
    carpeta = args.salida / "nif-duplicado"
    carpeta.mkdir(exist_ok=True)
    entrada = (args.salida / "interior" / "entrada.properties").read_text()
    for fichero in ("entrada.properties", "entrada2.properties"):
        (carpeta / fichero).write_text(entrada)
    (carpeta / "sin-borrador").touch()
    (carpeta / "telematico").touch()
    (carpeta / "errores-esperados.txt").write_text("102.GRV\n110.GRV 00000000T\n110.GRV NIF Reg: 2\n")
    rechazos.append("nif-duplicado")
    (args.salida / "rechazos.txt").write_text("\n".join(rechazos) + "\n")
    documentos = []
    for nombre, idioma in [("borrador-castellano", "C"), ("borrador-euskera", "E")]:
        carpeta = args.salida / nombre
        carpeta.mkdir(exist_ok=True)
        (carpeta / "entrada.properties").write_text((args.salida / "interior" / "entrada.properties").read_text())
        for marca in ("interesado", "hojas-internas"):
            (carpeta / marca).touch()
        if idioma == "E":
            (carpeta / "euskera").touch()
        documentos.append(nombre)
    (args.salida / "documentos.txt").write_text("\n".join(documentos) + "\n")
    (args.salida / "casos.json").write_text(json.dumps(registro, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    (args.salida / "casos.txt").write_text("".join(caso["nombre"] + "\n" for caso in registro), encoding="utf-8")


if __name__ == "__main__":
    main()
