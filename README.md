# CHIP-8 emulator

**CHIP-8** — интерпретируемый язык программирования, который был разработан Джозефом Вейзбекером в семидесятых для использования в RCA COSMAC VIP.

Эмулятор написан на Golang с использованием [Ebitengine](https://ebitengine.org).

_Space Invaders_

![Space Invaders](doc/invaders.jpg)

_IBM logo_

![IBM logo](doc/IBM_logo.jpg)

## Сборка и запуск

### Сборка

```bash
go build -o emulator
```

### Запуск

```bash
./emulator -rom=<path to ROM file>
```

## ROM'ы

Коллекция ROM'ов: https://github.com/kripod/chip8-roms

## Управление

| Клавиатура | CHIP-8 |
|------------|--------|
| 1 2 3 4    | 1 2 3 C|
| Q W E R    | 4 5 6 D|
| A S D F    | 7 8 9 E|
| Z X C V    | A 0 B F|
