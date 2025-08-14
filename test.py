impact=[
  [1, 1, 3, 10],
  [1, 1, 3, 10],
  [1, 1, 3, 10]
]

def greatestImpact(impact):
    impact_1 = 0 
    impact_2 = 0 
    impact_3 = 0 
    for i in range(len(impact)):
        for i in range(len(impact[i])):
            impact_1 += impact[i][1] 
            impact_2 += impact[i][2] 
            impact_3 += impact[i][3] 
    res = min(impact_1, impact_2, impact_3)
    if res == impact_1:
        return "Weather"
    if res == impact_2:
        return "Meal"
    if res == impact_3:
        return "Sleep"
    

print(greatestImpact(impact))