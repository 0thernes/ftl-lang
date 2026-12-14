-- Two-row Wagner-Fischer. Upstream ada/code.adb is the legacy full-matrix
-- program (both directions, command-line strings), so it is not the same work.
-- This file follows the current benchmark rules and is what the harness times.
with Ada.Command_Line; use Ada.Command_Line;
with Ada.Text_IO; use Ada.Text_IO;
with Ada.Integer_Text_IO;
with Ada.Real_Time; use Ada.Real_Time;
with Ada.Numerics.Long_Elementary_Functions;
with Ada.Strings.Unbounded; use Ada.Strings.Unbounded;

procedure Lev_Ada is
   type Int_Array is array (Natural range <>) of Integer;
   type Word_Array is array (Positive range <>) of Unbounded_String;

   function Lev (S1, S2 : String) return Integer is
      A : constant String := (if S1'Length <= S2'Length then S1 else S2);
      B : constant String := (if S1'Length <= S2'Length then S2 else S1);
      M : constant Natural := A'Length;
      N : constant Natural := B'Length;
      Prev : Int_Array (0 .. M);
      Curr : Int_Array (0 .. M);
      Cost : Integer;
   begin
      for I in 0 .. M loop
         Prev (I) := I;
      end loop;
      for J in 1 .. N loop
         Curr (0) := J;
         for I in 1 .. M loop
            if A (A'First + I - 1) = B (B'First + J - 1) then
               Cost := 0;
            else
               Cost := 1;
            end if;
            Curr (I) := Integer'Min (Integer'Min (Prev (I) + 1, Curr (I - 1) + 1), Prev (I - 1) + Cost);
         end loop;
         Prev := Curr;
      end loop;
      return Prev (M);
   end Lev;

   function All_Dist (Words : Word_Array) return Long_Long_Integer is
      Sum : Long_Long_Integer := 0;
   begin
      for I in Words'Range loop
         for J in I + 1 .. Words'Last loop
            Sum := Sum + Long_Long_Integer (Lev (To_String (Words (I)), To_String (Words (J))));
         end loop;
      end loop;
      return Sum;
   end All_Dist;

   Run_Ms : constant Integer := Integer'Value (Argument (1));
   Warmup : constant Integer := Integer'Value (Argument (2));
   File : File_Type;
   Words : Word_Array (1 .. 256);
   N : Natural := 0;
   Line : Unbounded_String;
   Start : Time;
   Elapsed : Time_Span;
   Total : Duration := 0.0;
   Budget : Duration;
   Runs : Natural := 0;
   Last : Long_Long_Integer := 0;
   Samples : array (1 .. 4096) of Duration;
   Sum, Mean, SS, Mn, Mx : Long_Float;
begin
   Open (File, In_File, Argument (3));
   while not End_Of_File (File) loop
      Line := To_Unbounded_String (Get_Line (File));
      if Length (Line) > 0 then
         N := N + 1;
         Words (N) := Line;
      end if;
   end loop;
   Close (File);

   Budget := Duration (Warmup) / 1000.0;
   while Total < Budget loop
      Start := Clock;
      Last := All_Dist (Words (1 .. N));
      Elapsed := Clock - Start;
      Total := Total + To_Duration (Elapsed);
   end loop;

   Total := 0.0;
   Budget := Duration (Run_Ms) / 1000.0;
   while Total < Budget and Runs < Samples'Last loop
      Start := Clock;
      Last := All_Dist (Words (1 .. N));
      Elapsed := Clock - Start;
      Runs := Runs + 1;
      Samples (Runs) := To_Duration (Elapsed);
      Total := Total + Samples (Runs);
   end loop;

   Sum := 0.0;
   Mn := Long_Float (Samples (1)) * 1000.0;
   Mx := Mn;
   for I in 1 .. Runs loop
      declare
         Ms : constant Long_Float := Long_Float (Samples (I)) * 1000.0;
      begin
         Sum := Sum + Ms;
         if Ms < Mn then Mn := Ms; end if;
         if Ms > Mx then Mx := Ms; end if;
      end;
   end loop;
   Mean := Sum / Long_Float (Runs);
   SS := 0.0;
   for I in 1 .. Runs loop
      declare
         D : constant Long_Float := Long_Float (Samples (I)) * 1000.0 - Mean;
      begin
         SS := SS + D * D;
      end;
   end loop;
   Ada.Text_IO.Put (Long_Float'Image (Mean));
   -- formatted below with a cleaner printer
   declare
      Std : constant Long_Float := Ada.Numerics.Long_Elementary_Functions.Sqrt (SS / Long_Float (Runs));
   begin
      Put_Line (Mean'Image & " " & Std'Image & " " & Mn'Image & " " & Mx'Image & " " & Runs'Image & " " & Last'Image);
   end;
end Lev_Ada;
