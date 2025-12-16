// This file is part of www.nand2tetris.org
// and the book "The Elements of Computing Systems"
// by Nisan and Schocken, MIT Press.
// File name: projects/06/pong/Fill.asm

// Fills the screen with black pixels.

   @8192
   D=A
   @count
   M=D // count = 8192

   @SCREEN
   D=A
   @address
   M=D // address = SCREEN

(LOOP)
   @address
   A=M
   M=-1 // RAM[address] = -1

   @address
   M=M+1 // address = address + 1

   @count
   M=M-1
   D=M

   @LOOP
   D;JNE // if (count != 0) goto LOOP

(INFINITE_LOOP)
   @INFINITE_LOOP
   0;JMP
