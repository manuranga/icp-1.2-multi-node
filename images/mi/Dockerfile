FROM eclipse-temurin:17-jdk
COPY dist /opt/mi
WORKDIR /opt/mi
RUN chmod +x bin/*.sh
EXPOSE 8290 9154
CMD ["bash", "bin/micro-integrator.sh"]
