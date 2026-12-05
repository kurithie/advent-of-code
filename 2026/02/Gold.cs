#!/usr/bin/env dotnet

char[] pattern = "roygbv".ToCharArray();
char[] patternOrder = "oygbvr".Reverse().ToArray();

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

int Value(int currentDistance, (char, int) wanted)
{
    (char key, int count) = wanted;
    return (count - 1) * 6 + DistanceToNext(currentDistance, key);
}

Console.WriteLine(
    File.ReadAllText("input.txt").TrimEnd()
    // "roygbvroygbvroygbv"
        .GroupBy(x => x)
        .Select(x => (x.Key, x.Count()))
        .OrderBy(x => Array.IndexOf(patternOrder, x.Key))
        .Aggregate(0, Value)
);