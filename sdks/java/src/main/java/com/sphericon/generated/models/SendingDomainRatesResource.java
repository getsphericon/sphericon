package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Complaint and bounce rates of one Sending domain over a trailing window (ADR 0011).Complaint rate is complaints / deliveries, both to the mailbox providers that report complaints(Outlook.com and the Yahoo family, ADR 0185), undefined while those deliveries are under thevolume floor; bounce rate is hard bounces / sent; sender rejection rate is sender rejections / sent.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SendingDomainRatesResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SendingDomainRatesResource} and sets the default values.
     */
    public SendingDomainRatesResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SendingDomainRatesResource}
     */
    @jakarta.annotation.Nonnull
    public static SendingDomainRatesResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SendingDomainRatesResource();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the bounceRate property value. Hard bounces over sent
     * @return a {@link RateTriple}
     */
    @jakarta.annotation.Nullable
    public RateTriple getBounceRate() {
        return this.backingStore.get("bounceRate");
    }
    /**
     * Gets the complaintCoverage property value. The share of the window&apos;s deliveries the Complaint rate counts: its deliveries over everydelivery; the rate is null when nothing was delivered
     * @return a {@link RateTriple}
     */
    @jakarta.annotation.Nullable
    public RateTriple getComplaintCoverage() {
        return this.backingStore.get("complaintCoverage");
    }
    /**
     * Gets the complaintRate property value. Complaints over deliveries, both to the mailbox providers that report complaints; the rateis null while those deliveries are under the Instance&apos;s floor of reporting deliveries
     * @return a {@link RateTriple}
     */
    @jakarta.annotation.Nullable
    public RateTriple getComplaintRate() {
        return this.backingStore.get("complaintRate");
    }
    /**
     * Gets the domain property value. The domain the rates are for
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDomain() {
        return this.backingStore.get("domain");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("bounceRate", (n) -> { this.setBounceRate(n.getObjectValue(RateTriple::createFromDiscriminatorValue)); });
        deserializerMap.put("complaintCoverage", (n) -> { this.setComplaintCoverage(n.getObjectValue(RateTriple::createFromDiscriminatorValue)); });
        deserializerMap.put("complaintRate", (n) -> { this.setComplaintRate(n.getObjectValue(RateTriple::createFromDiscriminatorValue)); });
        deserializerMap.put("domain", (n) -> { this.setDomain(n.getStringValue()); });
        deserializerMap.put("senderRejectionRate", (n) -> { this.setSenderRejectionRate(n.getObjectValue(RateTriple::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingDomainId", (n) -> { this.setSendingDomainId(n.getStringValue()); });
        deserializerMap.put("windowDays", (n) -> { this.setWindowDays(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the senderRejectionRate property value. Sender rejections over sent, temporary and permanent alike (ADR 0267): mail the receiving siderefused because of the sender or the message, not the address. They are in no bounce rate. Therate is null only when nothing was sent.
     * @return a {@link RateTriple}
     */
    @jakarta.annotation.Nullable
    public RateTriple getSenderRejectionRate() {
        return this.backingStore.get("senderRejectionRate");
    }
    /**
     * Gets the sendingDomainId property value. Sending domain id
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSendingDomainId() {
        return this.backingStore.get("sendingDomainId");
    }
    /**
     * Gets the windowDays property value. Trailing window the rates cover, in days
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getWindowDays() {
        return this.backingStore.get("windowDays");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("bounceRate", this.getBounceRate());
        writer.writeObjectValue("complaintCoverage", this.getComplaintCoverage());
        writer.writeObjectValue("complaintRate", this.getComplaintRate());
        writer.writeStringValue("domain", this.getDomain());
        writer.writeObjectValue("senderRejectionRate", this.getSenderRejectionRate());
        writer.writeStringValue("sendingDomainId", this.getSendingDomainId());
        writer.writeIntegerValue("windowDays", this.getWindowDays());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the bounceRate property value. Hard bounces over sent
     * @param value Value to set for the bounceRate property.
     */
    public void setBounceRate(@jakarta.annotation.Nullable final RateTriple value) {
        this.backingStore.set("bounceRate", value);
    }
    /**
     * Sets the complaintCoverage property value. The share of the window&apos;s deliveries the Complaint rate counts: its deliveries over everydelivery; the rate is null when nothing was delivered
     * @param value Value to set for the complaintCoverage property.
     */
    public void setComplaintCoverage(@jakarta.annotation.Nullable final RateTriple value) {
        this.backingStore.set("complaintCoverage", value);
    }
    /**
     * Sets the complaintRate property value. Complaints over deliveries, both to the mailbox providers that report complaints; the rateis null while those deliveries are under the Instance&apos;s floor of reporting deliveries
     * @param value Value to set for the complaintRate property.
     */
    public void setComplaintRate(@jakarta.annotation.Nullable final RateTriple value) {
        this.backingStore.set("complaintRate", value);
    }
    /**
     * Sets the domain property value. The domain the rates are for
     * @param value Value to set for the domain property.
     */
    public void setDomain(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("domain", value);
    }
    /**
     * Sets the senderRejectionRate property value. Sender rejections over sent, temporary and permanent alike (ADR 0267): mail the receiving siderefused because of the sender or the message, not the address. They are in no bounce rate. Therate is null only when nothing was sent.
     * @param value Value to set for the senderRejectionRate property.
     */
    public void setSenderRejectionRate(@jakarta.annotation.Nullable final RateTriple value) {
        this.backingStore.set("senderRejectionRate", value);
    }
    /**
     * Sets the sendingDomainId property value. Sending domain id
     * @param value Value to set for the sendingDomainId property.
     */
    public void setSendingDomainId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("sendingDomainId", value);
    }
    /**
     * Sets the windowDays property value. Trailing window the rates cover, in days
     * @param value Value to set for the windowDays property.
     */
    public void setWindowDays(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("windowDays", value);
    }
}
