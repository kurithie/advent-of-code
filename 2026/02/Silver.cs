#!/usr/bin/env dotnet

char[] pattern = "roygbv".ToCharArray();
int index = 1;

int DistanceToNext(int currentDistance, char wanted)
{
    for (int i = 1;  i <= pattern.Length; i++)
    {
        bool result = pattern[index++] == wanted;
        index %= pattern.Length;
        
        if(result)
        {
            return currentDistance + i;
        }
    }

    throw new Exception("🦜");
}

Console.WriteLine(
    File.ReadAllText("input.txt").TrimEnd()
    // "roygbv"
        .Aggregate(0, DistanceToNext));