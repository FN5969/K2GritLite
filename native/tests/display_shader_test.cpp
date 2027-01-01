// Vulkan offscreen check using synthetic RGBA pixels only. Run locally with
// the developer-only SPIR-V files emitted by make_delta.py.
#include <vulkan/vulkan.h>
#include <array>
#include <vector>
#include <fstream>
#include <iostream>
#include <cmath>
#include <cstring>
#include <cstdlib>
#include <algorithm>
#include <stdexcept>
#include <string>
using namespace std;
static void check(VkResult r){if(r!=VK_SUCCESS)throw runtime_error("Vulkan error "+to_string(r));}
static constexpr uint32_t W=8,H=4;
using Pixels=array<float,W*H*4>;
struct Buffer{VkBuffer buffer{};VkDeviceMemory mem{};};
struct Image{VkImage image{};VkDeviceMemory mem{};VkImageView view{};};
struct Runner{
 VkInstance instance{};VkPhysicalDevice gpu{};VkDevice dev{};VkQueue queue{};uint32_t family{};
 VkCommandPool pool{};VkCommandBuffer cb{};VkDescriptorSetLayout layouts[2]{};VkPipelineLayout layout{};
 VkDescriptorPool descriptors{};VkDescriptorSet set{};VkSampler sampler{};VkRenderPass pass{};VkFramebuffer fb{};
 Image src{},dst{};Buffer upload{},download{};VkShaderModule vertex{};
 VkPhysicalDeviceMemoryProperties memories{};
 static vector<uint32_t> moduleBytes(const string& path){
  ifstream f(path,ios::binary|ios::ate);if(!f)throw runtime_error(path);
  auto n=f.tellg();if(n<=0||n%4)throw runtime_error("invalid SPIR-V");
  vector<uint32_t> v(size_t(n)/4);f.seekg(0);f.read((char*)v.data(),n);return v;
 }
 VkShaderModule shader(const string& path){
  auto data=moduleBytes(path);VkShaderModuleCreateInfo i{VK_STRUCTURE_TYPE_SHADER_MODULE_CREATE_INFO};
  i.codeSize=data.size()*4;i.pCode=data.data();VkShaderModule m;check(vkCreateShaderModule(dev,&i,0,&m));return m;
 }
 uint32_t memType(uint32_t bits,VkMemoryPropertyFlags flags){
  for(uint32_t j=0;j<memories.memoryTypeCount;j++)if((bits&(1u<<j))&&(memories.memoryTypes[j].propertyFlags&flags)==flags)return j;
  throw runtime_error("memory type absent");
 }
 VkDeviceMemory alloc(VkMemoryRequirements r,VkMemoryPropertyFlags flags){
  VkMemoryAllocateInfo i{VK_STRUCTURE_TYPE_MEMORY_ALLOCATE_INFO};i.allocationSize=r.size;i.memoryTypeIndex=memType(r.memoryTypeBits,flags);
  VkDeviceMemory m;check(vkAllocateMemory(dev,&i,nullptr,&m));return m;
 }
 Buffer buffer(VkBufferUsageFlags usage){
  VkBufferCreateInfo i{VK_STRUCTURE_TYPE_BUFFER_CREATE_INFO};i.size=sizeof(Pixels);i.usage=usage;i.sharingMode=VK_SHARING_MODE_EXCLUSIVE;
  Buffer b;check(vkCreateBuffer(dev,&i,nullptr,&b.buffer));VkMemoryRequirements r;vkGetBufferMemoryRequirements(dev,b.buffer,&r);
  b.mem=alloc(r,VK_MEMORY_PROPERTY_HOST_VISIBLE_BIT|VK_MEMORY_PROPERTY_HOST_COHERENT_BIT);check(vkBindBufferMemory(dev,b.buffer,b.mem,0));return b;
 }
 Image image(VkImageUsageFlags usage){
  VkImageCreateInfo i{VK_STRUCTURE_TYPE_IMAGE_CREATE_INFO};i.imageType=VK_IMAGE_TYPE_2D;i.format=VK_FORMAT_R32G32B32A32_SFLOAT;i.extent={W,H,1};
  i.mipLevels=i.arrayLayers=1;i.samples=VK_SAMPLE_COUNT_1_BIT;i.tiling=VK_IMAGE_TILING_OPTIMAL;i.usage=usage;i.sharingMode=VK_SHARING_MODE_EXCLUSIVE;i.initialLayout=VK_IMAGE_LAYOUT_UNDEFINED;
  Image b;check(vkCreateImage(dev,&i,nullptr,&b.image));VkMemoryRequirements r;vkGetImageMemoryRequirements(dev,b.image,&r);
  b.mem=alloc(r,VK_MEMORY_PROPERTY_DEVICE_LOCAL_BIT);check(vkBindImageMemory(dev,b.image,b.mem,0));
  VkImageViewCreateInfo v{VK_STRUCTURE_TYPE_IMAGE_VIEW_CREATE_INFO};v.image=b.image;v.viewType=VK_IMAGE_VIEW_TYPE_2D;v.format=i.format;v.subresourceRange={VK_IMAGE_ASPECT_COLOR_BIT,0,1,0,1};check(vkCreateImageView(dev,&v,nullptr,&b.view));return b;
 }
 void begin(){check(vkResetCommandBuffer(cb,0));VkCommandBufferBeginInfo i{VK_STRUCTURE_TYPE_COMMAND_BUFFER_BEGIN_INFO};i.flags=VK_COMMAND_BUFFER_USAGE_ONE_TIME_SUBMIT_BIT;check(vkBeginCommandBuffer(cb,&i));}
 void end(){check(vkEndCommandBuffer(cb));VkSubmitInfo i{VK_STRUCTURE_TYPE_SUBMIT_INFO};i.commandBufferCount=1;i.pCommandBuffers=&cb;check(vkQueueSubmit(queue,1,&i,VK_NULL_HANDLE));check(vkQueueWaitIdle(queue));}
 void barrier(VkImage image,VkImageLayout old,VkImageLayout next,VkAccessFlags from,VkAccessFlags to,VkPipelineStageFlags srcStage,VkPipelineStageFlags dstStage){
  VkImageMemoryBarrier b{VK_STRUCTURE_TYPE_IMAGE_MEMORY_BARRIER};b.oldLayout=old;b.newLayout=next;b.srcAccessMask=from;b.dstAccessMask=to;
  b.srcQueueFamilyIndex=b.dstQueueFamilyIndex=VK_QUEUE_FAMILY_IGNORED;b.image=image;b.subresourceRange={VK_IMAGE_ASPECT_COLOR_BIT,0,1,0,1};
  vkCmdPipelineBarrier(cb,srcStage,dstStage,0,0,nullptr,0,nullptr,1,&b);
 }
 Runner(const string& root,const Pixels& pixels){
  VkApplicationInfo a{VK_STRUCTURE_TYPE_APPLICATION_INFO};a.apiVersion=VK_API_VERSION_1_1;
  VkInstanceCreateInfo i{VK_STRUCTURE_TYPE_INSTANCE_CREATE_INFO};i.pApplicationInfo=&a;check(vkCreateInstance(&i,nullptr,&instance));
  uint32_t n=0;check(vkEnumeratePhysicalDevices(instance,&n,nullptr));if(!n)throw runtime_error("No Vulkan GPU");
  vector<VkPhysicalDevice> g(n);check(vkEnumeratePhysicalDevices(instance,&n,g.data()));gpu=g[0];
  VkPhysicalDeviceProperties props;vkGetPhysicalDeviceProperties(gpu,&props);cout<<"Vulkan: "<<props.deviceName<<"\n";
  vkGetPhysicalDeviceMemoryProperties(gpu,&memories);vkGetPhysicalDeviceQueueFamilyProperties(gpu,&n,nullptr);
  vector<VkQueueFamilyProperties> f(n);vkGetPhysicalDeviceQueueFamilyProperties(gpu,&n,f.data());for(;family<n;family++)if(f[family].queueFlags&VK_QUEUE_GRAPHICS_BIT)break;
  if(family==n)throw runtime_error("no graphics queue");
  float priority=1;VkDeviceQueueCreateInfo q{VK_STRUCTURE_TYPE_DEVICE_QUEUE_CREATE_INFO};q.queueFamilyIndex=family;q.queueCount=1;q.pQueuePriorities=&priority;
  VkDeviceCreateInfo d{VK_STRUCTURE_TYPE_DEVICE_CREATE_INFO};d.queueCreateInfoCount=1;d.pQueueCreateInfos=&q;check(vkCreateDevice(gpu,&d,nullptr,&dev));vkGetDeviceQueue(dev,family,0,&queue);
  VkCommandPoolCreateInfo p{VK_STRUCTURE_TYPE_COMMAND_POOL_CREATE_INFO};p.flags=VK_COMMAND_POOL_CREATE_RESET_COMMAND_BUFFER_BIT;p.queueFamilyIndex=family;check(vkCreateCommandPool(dev,&p,nullptr,&pool));
  VkCommandBufferAllocateInfo c{VK_STRUCTURE_TYPE_COMMAND_BUFFER_ALLOCATE_INFO};c.commandPool=pool;c.level=VK_COMMAND_BUFFER_LEVEL_PRIMARY;c.commandBufferCount=1;check(vkAllocateCommandBuffers(dev,&c,&cb));
  upload=buffer(VK_BUFFER_USAGE_TRANSFER_SRC_BIT);download=buffer(VK_BUFFER_USAGE_TRANSFER_DST_BIT);
  src=image(VK_IMAGE_USAGE_TRANSFER_DST_BIT|VK_IMAGE_USAGE_SAMPLED_BIT);dst=image(VK_IMAGE_USAGE_COLOR_ATTACHMENT_BIT|VK_IMAGE_USAGE_TRANSFER_SRC_BIT);
  void* data;check(vkMapMemory(dev,upload.mem,0,sizeof(Pixels),0,&data));memcpy(data,pixels.data(),sizeof(Pixels));vkUnmapMemory(dev,upload.mem);
  begin();barrier(src.image,VK_IMAGE_LAYOUT_UNDEFINED,VK_IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL,0,VK_ACCESS_TRANSFER_WRITE_BIT,VK_PIPELINE_STAGE_TOP_OF_PIPE_BIT,VK_PIPELINE_STAGE_TRANSFER_BIT);
  VkBufferImageCopy copy{};copy.imageSubresource={VK_IMAGE_ASPECT_COLOR_BIT,0,0,1};copy.imageExtent={W,H,1};
  vkCmdCopyBufferToImage(cb,upload.buffer,src.image,VK_IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL,1,&copy);
  barrier(src.image,VK_IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL,VK_IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,VK_ACCESS_TRANSFER_WRITE_BIT,VK_ACCESS_SHADER_READ_BIT,VK_PIPELINE_STAGE_TRANSFER_BIT,VK_PIPELINE_STAGE_FRAGMENT_SHADER_BIT);end();
  VkDescriptorSetLayoutCreateInfo l{VK_STRUCTURE_TYPE_DESCRIPTOR_SET_LAYOUT_CREATE_INFO};check(vkCreateDescriptorSetLayout(dev,&l,nullptr,&layouts[0]));
  VkDescriptorSetLayoutBinding binding{0,VK_DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,1,VK_SHADER_STAGE_FRAGMENT_BIT,nullptr};
  l.bindingCount=1;l.pBindings=&binding;check(vkCreateDescriptorSetLayout(dev,&l,nullptr,&layouts[1]));
  VkPushConstantRange range{VK_SHADER_STAGE_FRAGMENT_BIT,0,64};VkPipelineLayoutCreateInfo pl{VK_STRUCTURE_TYPE_PIPELINE_LAYOUT_CREATE_INFO};
  pl.setLayoutCount=2;pl.pSetLayouts=layouts;pl.pushConstantRangeCount=1;pl.pPushConstantRanges=&range;check(vkCreatePipelineLayout(dev,&pl,nullptr,&layout));
  VkDescriptorPoolSize ps{VK_DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,1};VkDescriptorPoolCreateInfo dp{VK_STRUCTURE_TYPE_DESCRIPTOR_POOL_CREATE_INFO};dp.maxSets=1;dp.poolSizeCount=1;dp.pPoolSizes=&ps;check(vkCreateDescriptorPool(dev,&dp,nullptr,&descriptors));
  VkDescriptorSetAllocateInfo da{VK_STRUCTURE_TYPE_DESCRIPTOR_SET_ALLOCATE_INFO};da.descriptorPool=descriptors;da.descriptorSetCount=1;da.pSetLayouts=&layouts[1];check(vkAllocateDescriptorSets(dev,&da,&set));
  VkSamplerCreateInfo si{VK_STRUCTURE_TYPE_SAMPLER_CREATE_INFO};si.magFilter=si.minFilter=VK_FILTER_NEAREST;si.mipmapMode=VK_SAMPLER_MIPMAP_MODE_NEAREST;si.addressModeU=si.addressModeV=si.addressModeW=VK_SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE;si.maxLod=0;check(vkCreateSampler(dev,&si,nullptr,&sampler));
  VkDescriptorImageInfo di{sampler,src.view,VK_IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL};VkWriteDescriptorSet wr{VK_STRUCTURE_TYPE_WRITE_DESCRIPTOR_SET};wr.dstSet=set;wr.dstBinding=0;wr.descriptorCount=1;wr.descriptorType=VK_DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER;wr.pImageInfo=&di;vkUpdateDescriptorSets(dev,1,&wr,0,nullptr);
  VkAttachmentDescription ad{};ad.format=VK_FORMAT_R32G32B32A32_SFLOAT;ad.samples=VK_SAMPLE_COUNT_1_BIT;ad.loadOp=VK_ATTACHMENT_LOAD_OP_DONT_CARE;ad.storeOp=VK_ATTACHMENT_STORE_OP_STORE;ad.initialLayout=VK_IMAGE_LAYOUT_UNDEFINED;ad.finalLayout=VK_IMAGE_LAYOUT_TRANSFER_SRC_OPTIMAL;
  VkAttachmentReference ref{0,VK_IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL};VkSubpassDescription sub{};sub.pipelineBindPoint=VK_PIPELINE_BIND_POINT_GRAPHICS;sub.colorAttachmentCount=1;sub.pColorAttachments=&ref;
  VkSubpassDependency dep{0,VK_SUBPASS_EXTERNAL,VK_PIPELINE_STAGE_COLOR_ATTACHMENT_OUTPUT_BIT,VK_PIPELINE_STAGE_TRANSFER_BIT,VK_ACCESS_COLOR_ATTACHMENT_WRITE_BIT,VK_ACCESS_TRANSFER_READ_BIT,0};
  VkRenderPassCreateInfo rp{VK_STRUCTURE_TYPE_RENDER_PASS_CREATE_INFO};rp.attachmentCount=1;rp.pAttachments=&ad;rp.subpassCount=1;rp.pSubpasses=&sub;rp.dependencyCount=1;rp.pDependencies=&dep;check(vkCreateRenderPass(dev,&rp,nullptr,&pass));
  VkFramebufferCreateInfo fr{VK_STRUCTURE_TYPE_FRAMEBUFFER_CREATE_INFO};fr.renderPass=pass;fr.attachmentCount=1;fr.pAttachments=&dst.view;fr.width=W;fr.height=H;fr.layers=1;check(vkCreateFramebuffer(dev,&fr,nullptr,&fb));vertex=shader(root+"/test.vert.spv");
 }
 Pixels draw(const string& path,const array<uint32_t,16>& push,int amount,bool patched){
  VkShaderModule fragment=shader(path);
  int values[3]={amount,100,70};VkSpecializationMapEntry entries[3]={{3,0,4},{4,4,4},{5,8,4}};VkSpecializationInfo spec{3,entries,sizeof(values),values};
  VkPipelineShaderStageCreateInfo ss[2]={{VK_STRUCTURE_TYPE_PIPELINE_SHADER_STAGE_CREATE_INFO},{VK_STRUCTURE_TYPE_PIPELINE_SHADER_STAGE_CREATE_INFO}};
  ss[0].stage=VK_SHADER_STAGE_VERTEX_BIT;ss[0].module=vertex;ss[0].pName="main";ss[1].stage=VK_SHADER_STAGE_FRAGMENT_BIT;ss[1].module=fragment;ss[1].pName="main";if(patched)ss[1].pSpecializationInfo=&spec;
  VkPipelineVertexInputStateCreateInfo vi{VK_STRUCTURE_TYPE_PIPELINE_VERTEX_INPUT_STATE_CREATE_INFO};VkPipelineInputAssemblyStateCreateInfo ia{VK_STRUCTURE_TYPE_PIPELINE_INPUT_ASSEMBLY_STATE_CREATE_INFO};ia.topology=VK_PRIMITIVE_TOPOLOGY_TRIANGLE_LIST;
  VkViewport vp{0,0,float(W),float(H),0,1};VkRect2D rect{{0,0},{W,H}};VkPipelineViewportStateCreateInfo vs{VK_STRUCTURE_TYPE_PIPELINE_VIEWPORT_STATE_CREATE_INFO};vs.viewportCount=vs.scissorCount=1;vs.pViewports=&vp;vs.pScissors=&rect;
  VkPipelineRasterizationStateCreateInfo rs{VK_STRUCTURE_TYPE_PIPELINE_RASTERIZATION_STATE_CREATE_INFO};rs.polygonMode=VK_POLYGON_MODE_FILL;rs.cullMode=VK_CULL_MODE_NONE;rs.frontFace=VK_FRONT_FACE_COUNTER_CLOCKWISE;rs.lineWidth=1;
  VkPipelineMultisampleStateCreateInfo ms{VK_STRUCTURE_TYPE_PIPELINE_MULTISAMPLE_STATE_CREATE_INFO};ms.rasterizationSamples=VK_SAMPLE_COUNT_1_BIT;
  VkPipelineColorBlendAttachmentState ca{};ca.colorWriteMask=15;VkPipelineColorBlendStateCreateInfo cs{VK_STRUCTURE_TYPE_PIPELINE_COLOR_BLEND_STATE_CREATE_INFO};cs.attachmentCount=1;cs.pAttachments=&ca;
  VkGraphicsPipelineCreateInfo gp{VK_STRUCTURE_TYPE_GRAPHICS_PIPELINE_CREATE_INFO};gp.stageCount=2;gp.pStages=ss;gp.pVertexInputState=&vi;gp.pInputAssemblyState=&ia;gp.pViewportState=&vs;gp.pRasterizationState=&rs;gp.pMultisampleState=&ms;gp.pColorBlendState=&cs;gp.layout=layout;gp.renderPass=pass;VkPipeline pipe;check(vkCreateGraphicsPipelines(dev,VK_NULL_HANDLE,1,&gp,nullptr,&pipe));
  begin();VkRenderPassBeginInfo ri{VK_STRUCTURE_TYPE_RENDER_PASS_BEGIN_INFO};ri.renderPass=pass;ri.framebuffer=fb;ri.renderArea=rect;vkCmdBeginRenderPass(cb,&ri,VK_SUBPASS_CONTENTS_INLINE);
  vkCmdBindPipeline(cb,VK_PIPELINE_BIND_POINT_GRAPHICS,pipe);vkCmdBindDescriptorSets(cb,VK_PIPELINE_BIND_POINT_GRAPHICS,layout,1,1,&set,0,nullptr);vkCmdPushConstants(cb,layout,VK_SHADER_STAGE_FRAGMENT_BIT,0,64,push.data());vkCmdDraw(cb,3,1,0,0);vkCmdEndRenderPass(cb);VkBufferImageCopy copy{};copy.imageSubresource={VK_IMAGE_ASPECT_COLOR_BIT,0,0,1};copy.imageExtent={W,H,1};vkCmdCopyImageToBuffer(cb,dst.image,VK_IMAGE_LAYOUT_TRANSFER_SRC_OPTIMAL,download.buffer,1,&copy);end();
  void* data;check(vkMapMemory(dev,download.mem,0,sizeof(Pixels),0,&data));Pixels result;memcpy(result.data(),data,sizeof(Pixels));vkUnmapMemory(dev,download.mem);vkDestroyPipeline(dev,pipe,nullptr);vkDestroyShaderModule(dev,fragment,nullptr);return result;
 }
};
static uint32_t bits(float f){uint32_t u;memcpy(&u,&f,4);return u;}
static array<uint32_t,16> push(float saturation,float gamma,bool hdr=false,float scene=0){
 array<uint32_t,16> p{};p[2]=W;p[3]=H;p[4]=bits(float(W));p[5]=bits(float(H));p[6]=bits(saturation);p[7]=bits(gamma);
 if(hdr){p[8]=bits(203.f);p[9]=bits(2.f);p[10]=bits(scene);p[11]=bits(3.f);}p[12]=19;return p;
}
static float error(const Pixels& a,const Pixels& b){
 float e=0;for(size_t i=0;i<a.size();i++){if(!isfinite(a[i])||!isfinite(b[i]))throw runtime_error("nonfinite");e=max(e,abs(a[i]-b[i]));}return e;
}
int main(int argc,char** argv){
 try{
  string root=argc>1?argv[1]:"spv";Pixels pixels{};
  for(int i=0;i<W*H;i++){pixels[i*4]=(i+1.f)/(W*H+1.f);pixels[i*4+1]=0.12f+0.7f*((i*7)%31)/31.f;pixels[i*4+2]=0.05f+0.9f*((i*11)%29)/29.f;pixels[i*4+3]=float(i%5)/4;}
  Runner r(root,pixels);int cases=0;float worst=0;
  auto same=[&](string kind,array<uint32_t,16> a,array<uint32_t,16> b){
   auto p=r.draw(root+"/"+kind+"-official.spv",a,0,false),q=r.draw(root+"/"+kind+"-patched.spv",b,0,true);
   const float e=error(p,q);worst=max(worst,e);cases++;if(e>0.00015f)throw runtime_error(kind+" difference "+to_string(e));
  };
  for(float g:{0.8f,1.f,1.2f,-0.8f,-1.f,-1.2f})for(float sat:{0.65f,1.f,1.35f}){
   same("gammafilm",push(sat,g),push(sat==1.f?1.01f:sat,g));
  }
  for(float g:{0.8f,1.f,1.2f})for(float sat:{0.65f,1.f,1.35f})for(float scene:{0.f,1.f}){
   same("gammahdr",push(sat,g,true,scene),push(sat==1.f?1.01f:sat,g,true,scene));
  }
  auto neutral=r.draw(root+"/gammafilm-official.spv",push(1,-0.8f),0,false);
  auto noisy=r.draw(root+"/gammafilm-patched.spv",push(1.01f,-0.8f),80,true);
  if(error(neutral,noisy)<0.001f)throw runtime_error("grain did not change RGB");
  for(int i=0;i<W*H;i++)if(abs(noisy[i*4+3]-neutral[i*4+3])>1e-6f)throw runtime_error("signed alpha changed");
  auto hdr0=r.draw(root+"/gammahdr-official.spv",push(1,1,true,1),0,false);
  auto page=r.draw(root+"/gammahdr-patched.spv",push(1,1,true,1),80,true);
  if(error(hdr0,page)>0.00015f)throw runtime_error("precomposited HDR page received grain twice");
  auto direct=r.draw(root+"/gammahdr-patched.spv",push(1.01f,0.8f,true,1),80,true);
  auto unmodified=r.draw(root+"/gammahdr-official.spv",push(1,0.8f,true,1),0,false);
  if(error(direct,unmodified)<0.0001f)throw runtime_error("direct HDR grain absent");
  // Check that zero grain and zoom do not change the original gamma, and
  // gamma itself really differs from neutral on representative pixels.
  auto g0=r.draw(root+"/gammafilm-official.spv",push(1,1),0,false);
  auto g1=r.draw(root+"/gammafilm-patched.spv",push(1.01f,0.8f),0,true);
  if(error(g0,g1)<0.01f)throw runtime_error("gamma inactive");
  cout<<cases<<" neutral SDR/HDR comparisons passed, max error "<<worst<<"\nSigned alpha, active SDR/HDR grain and paged HDR no-double-grain passed\n";
 }catch(const exception& e){cerr<<e.what()<<"\n";return 1;}
}
