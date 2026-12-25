<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * One fact of a Destination's Consent history, at the time it occurred. The fields beside the kind are set on the kinds they describe and null on the rest
*/
class ConsentHistoryEntry implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConsentHistoryEntry and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConsentHistoryEntry
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConsentHistoryEntry {
        return new ConsentHistoryEntry();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the brand property value. The brand a Confirmation's evidence names, as an import or the API brought it; null without one
     * @return ConsentHistoryEntry_brand|null
    */
    public function getBrand(): ?ConsentHistoryEntry_brand {
        $val = $this->getBackingStore()->get('brand');
        if (is_null($val) || $val instanceof ConsentHistoryEntry_brand) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'brand'");
    }

    /**
     * Gets the captured property value. Whether a Confirmation, a return or a grant was recorded through a link of a Captured message, so it counts only for sends that a Test inbox captures; false on every other fact
     * @return bool|null
    */
    public function getCaptured(): ?bool {
        $val = $this->getBackingStore()->get('captured');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'captured'");
    }

    /**
     * Gets the changedNothing property value. An observation that occurred before the standing state and so changed nothing (ADR 0154): recorded at its own time, with no effect
     * @return bool|null
    */
    public function getChangedNothing(): ?bool {
        $val = $this->getBackingStore()->get('changedNothing');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'changedNothing'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'brand' => fn(ParseNode $n) => $o->setBrand($n->getObjectValue([ConsentHistoryEntry_brand::class, 'createFromDiscriminatorValue'])),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getBooleanValue()),
            'changedNothing' => fn(ParseNode $n) => $o->setChangedNothing($n->getBooleanValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(ConsentHistoryKind::class)),
            'liftedRefusal' => fn(ParseNode $n) => $o->setLiftedRefusal($n->getObjectValue([ConsentHistoryEntry_liftedRefusal::class, 'createFromDiscriminatorValue'])),
            'message' => fn(ParseNode $n) => $o->setMessage($n->getObjectValue([OptOutMessage::class, 'createFromDiscriminatorValue'])),
            'occurredAt' => fn(ParseNode $n) => $o->setOccurredAt($n->getDateTimeValue()),
            'provenance' => fn(ParseNode $n) => $o->setProvenance($n->getEnumValue(ConfirmationProvenance::class)),
            'returnVia' => fn(ParseNode $n) => $o->setReturnVia($n->getEnumValue(ConsentReturnVia::class)),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getObjectValue([SendingSource::class, 'createFromDiscriminatorValue'])),
            'source' => fn(ParseNode $n) => $o->setSource($n->getObjectValue([ConsentHistoryEntry_source::class, 'createFromDiscriminatorValue'])),
            'suppressionReason' => fn(ParseNode $n) => $o->setSuppressionReason($n->getEnumValue(SuppressionReason::class)),
            'trackingProvenance' => fn(ParseNode $n) => $o->setTrackingProvenance($n->getEnumValue(EngagementTrackingProvenance::class)),
            'via' => fn(ParseNode $n) => $o->setVia($n->getEnumValue(OptOutVia::class)),
            'wording' => fn(ParseNode $n) => $o->setWording($n->getObjectValue([ConsentHistoryEntry_wording::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. What the fact is
     * @return ConsentHistoryKind|null
    */
    public function getKind(): ?ConsentHistoryKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof ConsentHistoryKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the liftedRefusal property value. Whether the keyword Confirmation also lifted an SMS opt-out; null if the proof does not say
     * @return ConsentHistoryEntry_liftedRefusal|null
    */
    public function getLiftedRefusal(): ?ConsentHistoryEntry_liftedRefusal {
        $val = $this->getBackingStore()->get('liftedRefusal');
        if (is_null($val) || $val instanceof ConsentHistoryEntry_liftedRefusal) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'liftedRefusal'");
    }

    /**
     * Gets the message property value. The message whose link or button an opt-out used; null when it names none
     * @return OptOutMessage|null
    */
    public function getMessage(): ?OptOutMessage {
        $val = $this->getBackingStore()->get('message');
        if (is_null($val) || $val instanceof OptOutMessage) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'message'");
    }

    /**
     * Gets the occurredAt property value. When it occurred
     * @return DateTime|null
    */
    public function getOccurredAt(): ?DateTime {
        $val = $this->getBackingStore()->get('occurredAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'occurredAt'");
    }

    /**
     * Gets the provenance property value. How a Confirmation was obtained; null on every other kind
     * @return ConfirmationProvenance|null
    */
    public function getProvenance(): ?ConfirmationProvenance {
        $val = $this->getBackingStore()->get('provenance');
        if (is_null($val) || $val instanceof ConfirmationProvenance) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'provenance'");
    }

    /**
     * Gets the returnVia property value. How the opt-out was lifted, if the Event records a return origin
     * @return ConsentReturnVia|null
    */
    public function getReturnVia(): ?ConsentReturnVia {
        $val = $this->getBackingStore()->get('returnVia');
        if (is_null($val) || $val instanceof ConsentReturnVia) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'returnVia'");
    }

    /**
     * Gets the sendingSource property value. The Sending source of an opt-out or a return; null on every other kind, and on an email observation that changed nothing, which does not say which
     * @return SendingSource|null
    */
    public function getSendingSource(): ?SendingSource {
        $val = $this->getBackingStore()->get('sendingSource');
        if (is_null($val) || $val instanceof SendingSource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingSource'");
    }

    /**
     * Gets the source property value. Where a Confirmation's consent was collected, as an import or the API brought it; null without one
     * @return ConsentHistoryEntry_source|null
    */
    public function getSource(): ?ConsentHistoryEntry_source {
        $val = $this->getBackingStore()->get('source');
        if (is_null($val) || $val instanceof ConsentHistoryEntry_source) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'source'");
    }

    /**
     * Gets the suppressionReason property value. Why a Destination was suppressed, on a Suppression made or lifted; null on every other kind
     * @return SuppressionReason|null
    */
    public function getSuppressionReason(): ?SuppressionReason {
        $val = $this->getBackingStore()->get('suppressionReason');
        if (is_null($val) || $val instanceof SuppressionReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'suppressionReason'");
    }

    /**
     * Gets the trackingProvenance property value. Who recorded an Engagement tracking consent; null on every other kind
     * @return EngagementTrackingProvenance|null
    */
    public function getTrackingProvenance(): ?EngagementTrackingProvenance {
        $val = $this->getBackingStore()->get('trackingProvenance');
        if (is_null($val) || $val instanceof EngagementTrackingProvenance) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'trackingProvenance'");
    }

    /**
     * Gets the via property value. How the person stopped, on an opt-out; on a return `api` where the customer's server lifted the opt-out (ADR 0270). Null on every other kind and where the Event does not say
     * @return OptOutVia|null
    */
    public function getVia(): ?OptOutVia {
        $val = $this->getBackingStore()->get('via');
        if (is_null($val) || $val instanceof OptOutVia) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'via'");
    }

    /**
     * Gets the wording property value. The consent wording a Confirmation's evidence carries, as an import or the API brought it; null without one
     * @return ConsentHistoryEntry_wording|null
    */
    public function getWording(): ?ConsentHistoryEntry_wording {
        $val = $this->getBackingStore()->get('wording');
        if (is_null($val) || $val instanceof ConsentHistoryEntry_wording) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'wording'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('brand', $this->getBrand());
        $writer->writeBooleanValue('captured', $this->getCaptured());
        $writer->writeBooleanValue('changedNothing', $this->getChangedNothing());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('liftedRefusal', $this->getLiftedRefusal());
        $writer->writeObjectValue('message', $this->getMessage());
        $writer->writeDateTimeValue('occurredAt', $this->getOccurredAt());
        $writer->writeEnumValue('provenance', $this->getProvenance());
        $writer->writeEnumValue('returnVia', $this->getReturnVia());
        $writer->writeObjectValue('sendingSource', $this->getSendingSource());
        $writer->writeObjectValue('source', $this->getSource());
        $writer->writeEnumValue('suppressionReason', $this->getSuppressionReason());
        $writer->writeEnumValue('trackingProvenance', $this->getTrackingProvenance());
        $writer->writeEnumValue('via', $this->getVia());
        $writer->writeObjectValue('wording', $this->getWording());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the brand property value. The brand a Confirmation's evidence names, as an import or the API brought it; null without one
     * @param ConsentHistoryEntry_brand|null $value Value to set for the brand property.
    */
    public function setBrand(?ConsentHistoryEntry_brand $value): void {
        $this->getBackingStore()->set('brand', $value);
    }

    /**
     * Sets the captured property value. Whether a Confirmation, a return or a grant was recorded through a link of a Captured message, so it counts only for sends that a Test inbox captures; false on every other fact
     * @param bool|null $value Value to set for the captured property.
    */
    public function setCaptured(?bool $value): void {
        $this->getBackingStore()->set('captured', $value);
    }

    /**
     * Sets the changedNothing property value. An observation that occurred before the standing state and so changed nothing (ADR 0154): recorded at its own time, with no effect
     * @param bool|null $value Value to set for the changedNothing property.
    */
    public function setChangedNothing(?bool $value): void {
        $this->getBackingStore()->set('changedNothing', $value);
    }

    /**
     * Sets the kind property value. What the fact is
     * @param ConsentHistoryKind|null $value Value to set for the kind property.
    */
    public function setKind(?ConsentHistoryKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the liftedRefusal property value. Whether the keyword Confirmation also lifted an SMS opt-out; null if the proof does not say
     * @param ConsentHistoryEntry_liftedRefusal|null $value Value to set for the liftedRefusal property.
    */
    public function setLiftedRefusal(?ConsentHistoryEntry_liftedRefusal $value): void {
        $this->getBackingStore()->set('liftedRefusal', $value);
    }

    /**
     * Sets the message property value. The message whose link or button an opt-out used; null when it names none
     * @param OptOutMessage|null $value Value to set for the message property.
    */
    public function setMessage(?OptOutMessage $value): void {
        $this->getBackingStore()->set('message', $value);
    }

    /**
     * Sets the occurredAt property value. When it occurred
     * @param DateTime|null $value Value to set for the occurredAt property.
    */
    public function setOccurredAt(?DateTime $value): void {
        $this->getBackingStore()->set('occurredAt', $value);
    }

    /**
     * Sets the provenance property value. How a Confirmation was obtained; null on every other kind
     * @param ConfirmationProvenance|null $value Value to set for the provenance property.
    */
    public function setProvenance(?ConfirmationProvenance $value): void {
        $this->getBackingStore()->set('provenance', $value);
    }

    /**
     * Sets the returnVia property value. How the opt-out was lifted, if the Event records a return origin
     * @param ConsentReturnVia|null $value Value to set for the returnVia property.
    */
    public function setReturnVia(?ConsentReturnVia $value): void {
        $this->getBackingStore()->set('returnVia', $value);
    }

    /**
     * Sets the sendingSource property value. The Sending source of an opt-out or a return; null on every other kind, and on an email observation that changed nothing, which does not say which
     * @param SendingSource|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?SendingSource $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

    /**
     * Sets the source property value. Where a Confirmation's consent was collected, as an import or the API brought it; null without one
     * @param ConsentHistoryEntry_source|null $value Value to set for the source property.
    */
    public function setSource(?ConsentHistoryEntry_source $value): void {
        $this->getBackingStore()->set('source', $value);
    }

    /**
     * Sets the suppressionReason property value. Why a Destination was suppressed, on a Suppression made or lifted; null on every other kind
     * @param SuppressionReason|null $value Value to set for the suppressionReason property.
    */
    public function setSuppressionReason(?SuppressionReason $value): void {
        $this->getBackingStore()->set('suppressionReason', $value);
    }

    /**
     * Sets the trackingProvenance property value. Who recorded an Engagement tracking consent; null on every other kind
     * @param EngagementTrackingProvenance|null $value Value to set for the trackingProvenance property.
    */
    public function setTrackingProvenance(?EngagementTrackingProvenance $value): void {
        $this->getBackingStore()->set('trackingProvenance', $value);
    }

    /**
     * Sets the via property value. How the person stopped, on an opt-out; on a return `api` where the customer's server lifted the opt-out (ADR 0270). Null on every other kind and where the Event does not say
     * @param OptOutVia|null $value Value to set for the via property.
    */
    public function setVia(?OptOutVia $value): void {
        $this->getBackingStore()->set('via', $value);
    }

    /**
     * Sets the wording property value. The consent wording a Confirmation's evidence carries, as an import or the API brought it; null without one
     * @param ConsentHistoryEntry_wording|null $value Value to set for the wording property.
    */
    public function setWording(?ConsentHistoryEntry_wording $value): void {
        $this->getBackingStore()->set('wording', $value);
    }

}
