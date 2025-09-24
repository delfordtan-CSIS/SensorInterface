<script lang="ts">
    import { Button, Hr, Input, Label } from "flowbite-svelte";
    import Svelecte from "svelecte";

    let selectedMotor;
    let motorList = ["Ponita", "Banana", "Carrot", "Carbine"];
</script>

<!-- <div class="grid grid-cols-3 w-full">

  <div class="grid place-items-center place-content-start auto-rows-min gap-y-3 gap-x-4 border-2">
>
    <div class="w-1/2 mx-auto">
      <Svelecte class="w-full" options={motorList} bind:value={selectedMotor} />
    </div>

    <Button class="justify-self-center w-fit">Add New…</Button>
    <Button class="justify-self-center w-fit">Add New…</Button>
  </div>

  <div class="flex items-center justify-center"><h1>YO</h1></div>
  <div class="grid place-items-center"><div>Text</div></div>
</div> -->

<div class="w-full grid grid-cols-7 place-items-center">
    <div class="grid col-span-6 grid-cols-3 w-full h-full items-center">
        <!-- Select Company -->
        <div class="h-95/100">
            <div class="h-fit grid place-items-center auto-rows-min gap-y-5">
                <h1 class="font-bold text-3xl">Select Company</h1>
                <!-- 50% of this grid cell, centered -->
                <div class="w-1/2 mx-auto">
                    <Svelecte
                        class="w-full"
                        options={motorList}
                        bind:value={selectedMotor}
                    />
                </div>

                <Hr class="my-8 w-64 md:bg-black md:text-amber-900">or</Hr>

                <h1 class="font-bold text-xl">New Customer Details</h1>
                <div class="w-3/4">
                    <form>
                        <div class="mb-6 grid gap-2">
                            <div>
                                <Label for="company" class="mb-2">Company</Label
                                >
                                <Input type="text" id="company" required />
                            </div>
                            <div>
                                <Label for="contact_person" class="mb-2"
                                    >Contact Person</Label
                                >
                                <Input
                                    type="text"
                                    id="contact_person"
                                    required
                                />
                            </div>
                        </div>
                        <br />
                        <div class="text-center">
                            <Button type="submit">Submit</Button>
                        </div>
                    </form>
                </div>
            </div>
        </div>

        <!-- Select Model -->
        <div class="h-95/100">
            <div class="h-fit grid place-items-center auto-rows-min gap-y-5">
                <h1 class="font-bold text-3xl">Select Model</h1>
                <!-- 50% of this grid cell, centered -->
                <div class="w-1/2 mx-auto">
                    <Svelecte
                        class="w-full"
                        options={motorList}
                        bind:value={selectedMotor}
                    />
                </div>

                <Hr class="my-8 w-64 md:bg-black md:text-amber-900">or</Hr>

                <h1 class="font-bold text-xl">New Gearmotor Details</h1>
                <div class="w-3/4">
                    <form>
                        <div class="mb-6 grid gap-2">
                            <div>
                                <Label for="gmserial" class="mb-2"
                                    >Gearmotor Serial No.</Label
                                >
                                <Input type="text" id="motorserial" required />
                            </div>
                            <div>
                                <Label for="gmpid" class="mb-2"
                                    >Gearmotor PID no.</Label
                                >
                                <Input type="text" id="motorpid" required />
                            </div>
                            <div>
                                <Label for="gmmodel" class="mb-2"
                                    >Gearmotor Model no.</Label
                                >
                                <Input type="text" id="motormodel" required />
                            </div>
                            <div>
                                <Label for="gmratio" class="mb-2">Ratio</Label>
                                <Input type="text" id="motorratio" required />
                            </div>
                            <div>
                                <Label for="gmsf" class="mb-2"
                                    >Service Factor</Label
                                >
                                <Input type="text" id="motorsf" required />
                            </div>
                        </div>
                        <br />
                        <div class="text-center">
                            <Button type="submit">Submit</Button>
                        </div>
                    </form>
                </div>
            </div>
        </div>

        <!-- Select Unit -->
        <div class="h-95/100">
            <div class="h-fit grid place-items-center auto-rows-min gap-y-5">
                <h1 class="font-bold text-3xl">Select Unit</h1>
                <!-- 50% of this grid cell, centered -->
                <div class="w-1/2 mx-auto">
                    <Svelecte
                        class="w-full"
                        options={motorList}
                        bind:value={selectedMotor}
                    />
                </div>

                <Hr class="my-8 w-64 md:bg-black md:text-amber-900">or</Hr>

                <h1 class="font-bold text-xl">New Motor Details</h1>
                <div class="w-3/4">
                    <form>
                        <div class="mb-6 grid gap-2">
                            <div>
                                <Label for="mserial" class="mb-2"
                                    >Motor Serial no.</Label
                                >
                                <Input type="text" id="mserial" required />
                            </div>
                            <div>
                                <Label for="mratedpow" class="mb-2"
                                    >Rated Power (kW)</Label
                                >
                                <Input type="text" id="mratedpow" required />
                            </div>
                            <div>
                                <Label for="mratedvol" class="mb-2"
                                    >Rated Voltage (V)</Label
                                >
                                <Input type="text" id="mratedvol" required />
                            </div>
                            <div>
                                <Label for="mratedcurrent" class="mb-2"
                                    >Rated Current (A)</Label
                                >
                                <Input
                                    type="text"
                                    id="mratedcurrent"
                                    required
                                />
                            </div>
                            <div>
                                <Label for="mratedfreq" class="mb-2"
                                    >Rated Frequency (Hz)</Label
                                >
                                <Input type="text" id="mratedfreq" required />
                            </div>
                            <div>
                                <Label for="mratedspd" class="mb-2"
                                    >Rated Speed (RPM)</Label
                                >
                                <Input type="text" id="mratedspd" required />
                            </div>
                            <div>
                                <Label for="mconnection" class="mb-2"
                                    >Connection</Label
                                >
                                <Input type="text" id="mconnection" required />
                            </div>
                        </div>
                        <br />
                        <div class="text-center">
                            <Button type="submit">Submit</Button>
                        </div>
                    </form>
                </div>
            </div>
        </div>
    </div>

    <Button class="w-fit h-fit transition active:scale-95 focus-visible:ring-4 focus-visible:ring-sky-300" onclick={()=> {console.log("hey")}} >Start Test</Button>
</div>
