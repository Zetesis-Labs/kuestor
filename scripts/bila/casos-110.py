#!/usr/bin/env python3
"""Materializa los casos sintéticos del laboratorio Java del 110/111 fuera del repositorio."""
import argparse
import json
from pathlib import Path

BASE = {
    "declaracion.impActArtisticasContribuyentes": "2",
    "declaracion.impActArtisticasCantAbonadas": "1000.00",
    "declaracion.impActArtisticasRetenciones": "150.00",
    "declaracion.impTrabajoContribuyentes": "1",
    "declaracion.impTrabajoCantAbonadas": "2000.00",
    "declaracion.impTrabajoRetenciones": "300.00",
}
CUENTA = {
    "presentacion.ibanPais": "ES", "presentacion.ibanDC": "91", "presentacion.entidad": "2100",
    "presentacion.sucursal": "0418", "presentacion.dc": "45", "presentacion.numCuenta": "0200051332",
    "presentacion.nomEntidad": "ENTIDAD SINTETICA",
}
RET_IGUAL_CANT = {**BASE, "declaracion.impActArtisticasRetenciones": "1000.00"}
RET_SIN_CONTRIBUYENTES = {**BASE, "declaracion.impActArtisticasContribuyentes": "0", "declaracion.impActArtisticasCantAbonadas": "0.00"}
CONCEPTO_07 = "Rendimentos de actividades profesionales"


def casos():
    return [
        ("base-telematico", BASE, ("telematico", "sin-borrador"), {}),
        ("base-borrador", BASE, ("interesado",), {}),
        ("base-papel", BASE, ("sin-borrador", "interesado"), {}),
        ("base-euskera", BASE, ("telematico", "sin-borrador", "euskera"), {}),
        ("ret-igual-cant", RET_IGUAL_CANT, ("telematico", "sin-borrador"), {
            "errores-pantalla-esperados.txt": "ERROR_RETEN_MAYOR_CANT_ABONADA\t[impActArtisticasRetenciones]\tLa retención introducida debe ser inferior a la cantidad abonada: " + CONCEPTO_07 + "\n"}),
        ("ret-sin-contribuyentes", RET_SIN_CONTRIBUYENTES, ("telematico", "sin-borrador"), {
            "errores-pantalla-esperados.txt": "ERROR_INFORMAR_NUM_CONTRIB_CANT_ABONADA\t[impActArtisticasContribuyentes, impActArtisticasCantAbonadas]\tSi introduce el importe de las retenciones, debe indicar el número de contribuyentes y las cantidades abonadas: " + CONCEPTO_07 + "\n",
            "errores-esperados.txt": "Falta Dato Obligatorio. Partida 7\nError en Registros del Fichero Principal.\n"}),
        ("con-cuenta", {**BASE, **CUENTA}, ("telematico", "sin-borrador"), {}),
        ("mensual-2m", {**BASE, "cabecera.idPeriodo": "2M"}, ("telematico", "sin-borrador"), {
            "aviso-accion-esperado.txt": "BLOQUEANTE\tHa seleccionado un periodo mensual y su situación tributaria no es Gran Empresa. Modifique el periodo o su situación tributaria.\n"}),
        ("mensual-2m-gran-empresa", {**BASE, "cabecera.idPeriodo": "2M", "yt.granEmpresa": "true", "yt.noGranEmpresa": "false"}, ("telematico", "sin-borrador"), {}),
        ("mensual-2m-papel", {**BASE, "cabecera.idPeriodo": "2M", "yt.granEmpresa": "true", "yt.noGranEmpresa": "false"}, ("sin-borrador",), {
            "errores-esperados.txt": "El modelo 111 (Grandes Empresas) sólo puede presentarse telemáticamente por Internet\nError en Registros del Fichero Principal.\n"}),
        ("complementaria", {**BASE, "cabecera.complementaria": "S"}, ("telematico", "sin-borrador"), {}),
        ("nombre-acentos", {**BASE, "declarante.nombre": "JOSÉ", "declarante.apellido1": "PEÑA", "declarante.apellido2": "GÓMEZ"}, ("telematico", "sin-borrador"), {}),
        ("papel-administracion", BASE, ("sin-borrador", "interesado", "administracion"), {}),
        ("fecha-incorrecta", {**BASE, "presentacion.mes": "04"}, ("telematico", "sin-borrador"), {}),
    ]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("salida", type=Path)
    args = parser.parse_args()
    registro = []
    for nombre, datos, marcas, esperados in casos():
        carpeta = args.salida / nombre
        carpeta.mkdir(parents=True, exist_ok=True)
        (carpeta / "entrada.properties").write_text("".join(f"{clave}={valor}\n" for clave, valor in sorted(datos.items())), encoding="utf-8")
        for marca in marcas:
            (carpeta / marca).touch()
        for fichero, contenido in esperados.items():
            (carpeta / fichero).write_text(contenido, encoding="utf-8")
        registro.append({"nombre": nombre, "marcas": list(marcas), "entrada": datos, "esperados": sorted(esperados)})
    (args.salida / "casos.json").write_text(json.dumps(registro, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    (args.salida / "casos.txt").write_text("".join(caso["nombre"] + "\n" for caso in registro), encoding="utf-8")


if __name__ == "__main__":
    main()
