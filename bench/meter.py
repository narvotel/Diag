"""本地可重复的诊断试验信号，不接触真实设备。"""
class Meter:
    def __init__(self, temperature: float, pressure: float):
        self.values = {'temperature': temperature, 'pressure': pressure}
        self.reads = 0

    def read(self, channel: str):
        self.reads += 1
        return {'value': self.values[channel], 'count': self.reads}


def correct(reading):
    if reading['value'] < 0:
        raise ValueError('测量信号超出试验量程')
    return {**reading, 'value': round(reading['value'], 3)}


def indicate(reading, unit: str):
    return [{'label':'测量值','value':reading['value'],'unit':unit},
            {'label':'采集序号','value':reading['count']}]


def over(reading, limit: float):
    return {'result':reading['value'] > limit,
            'reason':f"实测 {reading['value']}，上限 {limit}"}
