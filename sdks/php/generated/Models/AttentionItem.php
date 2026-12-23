<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * One current item in the Workspace's Needs attention report.
*/
class AttentionItem implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AttentionItem and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AttentionItem
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AttentionItem {
        return new AttentionItem();
    }

    /**
     * Gets the abuse property value. The Sending domain, the rate and the counts behind a `deliverabilityWarning` item, one item per Sending domain and rate.
     * @return AbuseWarning|null
    */
    public function getAbuse(): ?AbuseWarning {
        $val = $this->getBackingStore()->get('abuse');
        if (is_null($val) || $val instanceof AbuseWarning) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'abuse'");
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
     * Gets the affectedAutomations property value. Automations whose quiet Triggers are explained by this Quiet Event source (ADR 0164).
     * @return array<AttentionAutomationObject>|null
    */
    public function getAffectedAutomations(): ?array {
        $val = $this->getBackingStore()->get('affectedAutomations');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AttentionAutomationObject::class);
            /** @var array<AttentionAutomationObject>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'affectedAutomations'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the bounces property value. The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, set on a `broadcastHeld` item whose Broadcast is held for them only.
     * @return AttentionBounces|null
    */
    public function getBounces(): ?AttentionBounces {
        $val = $this->getBackingStore()->get('bounces');
        if (is_null($val) || $val instanceof AttentionBounces) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bounces'");
    }

    /**
     * Gets the contentRefusals property value. The figures of an SMS broadcast held for repeated content refusals (ADR 0290).
     * @return AttentionContentRefusals|null
    */
    public function getContentRefusals(): ?AttentionContentRefusals {
        $val = $this->getBackingStore()->get('contentRefusals');
        if (is_null($val) || $val instanceof AttentionContentRefusals) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contentRefusals'");
    }

    /**
     * Gets the count property value. How many the item stands for: failed runs of an Automation, the estimated audience of a `scheduledBroadcastOverSendCap` Broadcast, the Sender rejections of a `mailboxProviderRejectsSendingDomain` item, 1 for every other kind.
     * @return int|null
    */
    public function getCount(): ?int {
        $val = $this->getBackingStore()->get('count');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'count'");
    }

    /**
     * Gets the object property value. The affected object, null when the console's item has no individual object.
     * @return AttentionObject|null
    */
    public function getEscapedObject(): ?AttentionObject {
        $val = $this->getBackingStore()->get('escapedObject');
        if (is_null($val) || $val instanceof AttentionObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'escapedObject'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'abuse' => fn(ParseNode $n) => $o->setAbuse($n->getObjectValue([AbuseWarning::class, 'createFromDiscriminatorValue'])),
            'affectedAutomations' => fn(ParseNode $n) => $o->setAffectedAutomations($n->getCollectionOfObjectValues([AttentionAutomationObject::class, 'createFromDiscriminatorValue'])),
            'bounces' => fn(ParseNode $n) => $o->setBounces($n->getObjectValue([AttentionBounces::class, 'createFromDiscriminatorValue'])),
            'contentRefusals' => fn(ParseNode $n) => $o->setContentRefusals($n->getObjectValue([AttentionContentRefusals::class, 'createFromDiscriminatorValue'])),
            'count' => fn(ParseNode $n) => $o->setCount($n->getIntegerValue()),
            'object' => fn(ParseNode $n) => $o->setEscapedObject($n->getObjectValue([AttentionObject::class, 'createFromDiscriminatorValue'])),
            'holdReason' => fn(ParseNode $n) => $o->setHoldReason($n->getEnumValue(HoldReason::class)),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AttentionKind::class)),
            'mailboxProvider' => fn(ParseNode $n) => $o->setMailboxProvider($n->getEnumValue(MailboxProvider::class)),
            'severity' => fn(ParseNode $n) => $o->setSeverity($n->getEnumValue(AttentionSeverity::class)),
            'since' => fn(ParseNode $n) => $o->setSince($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'statusCode' => fn(ParseNode $n) => $o->setStatusCode($n->getObjectValue([AttentionItem_statusCode::class, 'createFromDiscriminatorValue'])),
            'streamId' => fn(ParseNode $n) => $o->setStreamId($n->getStringValue()),
            'streamName' => fn(ParseNode $n) => $o->setStreamName($n->getStringValue()),
            'topicId' => fn(ParseNode $n) => $o->setTopicId($n->getStringValue()),
            'topicName' => fn(ParseNode $n) => $o->setTopicName($n->getStringValue()),
        ];
    }

    /**
     * Gets the holdReason property value. The reason a broadcast is held or an automation cannot send.
     * @return HoldReason|null
    */
    public function getHoldReason(): ?HoldReason {
        $val = $this->getBackingStore()->get('holdReason');
        if (is_null($val) || $val instanceof HoldReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'holdReason'");
    }

    /**
     * Gets the kind property value. What a Needs attention item is about
     * @return AttentionKind|null
    */
    public function getKind(): ?AttentionKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AttentionKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the mailboxProvider property value. The Mailbox provider that rejects the Sending domain's mail, set on a `mailboxProviderRejectsSendingDomain` item only.
     * @return MailboxProvider|null
    */
    public function getMailboxProvider(): ?MailboxProvider {
        $val = $this->getBackingStore()->get('mailboxProvider');
        if (is_null($val) || $val instanceof MailboxProvider) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'mailboxProvider'");
    }

    /**
     * Gets the severity property value. What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
     * @return AttentionSeverity|null
    */
    public function getSeverity(): ?AttentionSeverity {
        $val = $this->getBackingStore()->get('severity');
        if (is_null($val) || $val instanceof AttentionSeverity) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'severity'");
    }

    /**
     * Gets the since property value. When the problem began, when known.
     * @return Timestamp|null
    */
    public function getSince(): ?Timestamp {
        $val = $this->getBackingStore()->get('since');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'since'");
    }

    /**
     * Gets the statusCode property value. The most frequent enhanced status code of the rejections, set on a `mailboxProviderRejectsSendingDomain` item only. The provider's answer is left out: it can quote the recipient's address.
     * @return AttentionItem_statusCode|null
    */
    public function getStatusCode(): ?AttentionItem_statusCode {
        $val = $this->getBackingStore()->get('statusCode');
        if (is_null($val) || $val instanceof AttentionItem_statusCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'statusCode'");
    }

    /**
     * Gets the streamId property value. The Import stream a `connectionImportStreamNotOffered` item is about, by its stable identifier
     * @return string|null
    */
    public function getStreamId(): ?string {
        $val = $this->getBackingStore()->get('streamId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'streamId'");
    }

    /**
     * Gets the streamName property value. The name the adapter's manifest last gave that Import stream
     * @return string|null
    */
    public function getStreamName(): ?string {
        $val = $this->getBackingStore()->get('streamName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'streamName'");
    }

    /**
     * Gets the topicId property value. The topic a `connectionTopicNotOffered` item is about, by its stable identifier
     * @return string|null
    */
    public function getTopicId(): ?string {
        $val = $this->getBackingStore()->get('topicId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'topicId'");
    }

    /**
     * Gets the topicName property value. The name the adapter's manifest last gave that topic
     * @return string|null
    */
    public function getTopicName(): ?string {
        $val = $this->getBackingStore()->get('topicName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'topicName'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('abuse', $this->getAbuse());
        $writer->writeCollectionOfObjectValues('affectedAutomations', $this->getAffectedAutomations());
        $writer->writeObjectValue('bounces', $this->getBounces());
        $writer->writeObjectValue('contentRefusals', $this->getContentRefusals());
        $writer->writeIntegerValue('count', $this->getCount());
        $writer->writeObjectValue('object', $this->getEscapedObject());
        $writer->writeEnumValue('holdReason', $this->getHoldReason());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeEnumValue('mailboxProvider', $this->getMailboxProvider());
        $writer->writeEnumValue('severity', $this->getSeverity());
        $writer->writeObjectValue('since', $this->getSince());
        $writer->writeObjectValue('statusCode', $this->getStatusCode());
        $writer->writeStringValue('streamId', $this->getStreamId());
        $writer->writeStringValue('streamName', $this->getStreamName());
        $writer->writeStringValue('topicId', $this->getTopicId());
        $writer->writeStringValue('topicName', $this->getTopicName());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the abuse property value. The Sending domain, the rate and the counts behind a `deliverabilityWarning` item, one item per Sending domain and rate.
     * @param AbuseWarning|null $value Value to set for the abuse property.
    */
    public function setAbuse(?AbuseWarning $value): void {
        $this->getBackingStore()->set('abuse', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the affectedAutomations property value. Automations whose quiet Triggers are explained by this Quiet Event source (ADR 0164).
     * @param array<AttentionAutomationObject>|null $value Value to set for the affectedAutomations property.
    */
    public function setAffectedAutomations(?array $value): void {
        $this->getBackingStore()->set('affectedAutomations', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the bounces property value. The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, set on a `broadcastHeld` item whose Broadcast is held for them only.
     * @param AttentionBounces|null $value Value to set for the bounces property.
    */
    public function setBounces(?AttentionBounces $value): void {
        $this->getBackingStore()->set('bounces', $value);
    }

    /**
     * Sets the contentRefusals property value. The figures of an SMS broadcast held for repeated content refusals (ADR 0290).
     * @param AttentionContentRefusals|null $value Value to set for the contentRefusals property.
    */
    public function setContentRefusals(?AttentionContentRefusals $value): void {
        $this->getBackingStore()->set('contentRefusals', $value);
    }

    /**
     * Sets the count property value. How many the item stands for: failed runs of an Automation, the estimated audience of a `scheduledBroadcastOverSendCap` Broadcast, the Sender rejections of a `mailboxProviderRejectsSendingDomain` item, 1 for every other kind.
     * @param int|null $value Value to set for the count property.
    */
    public function setCount(?int $value): void {
        $this->getBackingStore()->set('count', $value);
    }

    /**
     * Sets the object property value. The affected object, null when the console's item has no individual object.
     * @param AttentionObject|null $value Value to set for the object property.
    */
    public function setEscapedObject(?AttentionObject $value): void {
        $this->getBackingStore()->set('escapedObject', $value);
    }

    /**
     * Sets the holdReason property value. The reason a broadcast is held or an automation cannot send.
     * @param HoldReason|null $value Value to set for the holdReason property.
    */
    public function setHoldReason(?HoldReason $value): void {
        $this->getBackingStore()->set('holdReason', $value);
    }

    /**
     * Sets the kind property value. What a Needs attention item is about
     * @param AttentionKind|null $value Value to set for the kind property.
    */
    public function setKind(?AttentionKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the mailboxProvider property value. The Mailbox provider that rejects the Sending domain's mail, set on a `mailboxProviderRejectsSendingDomain` item only.
     * @param MailboxProvider|null $value Value to set for the mailboxProvider property.
    */
    public function setMailboxProvider(?MailboxProvider $value): void {
        $this->getBackingStore()->set('mailboxProvider', $value);
    }

    /**
     * Sets the severity property value. What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
     * @param AttentionSeverity|null $value Value to set for the severity property.
    */
    public function setSeverity(?AttentionSeverity $value): void {
        $this->getBackingStore()->set('severity', $value);
    }

    /**
     * Sets the since property value. When the problem began, when known.
     * @param Timestamp|null $value Value to set for the since property.
    */
    public function setSince(?Timestamp $value): void {
        $this->getBackingStore()->set('since', $value);
    }

    /**
     * Sets the statusCode property value. The most frequent enhanced status code of the rejections, set on a `mailboxProviderRejectsSendingDomain` item only. The provider's answer is left out: it can quote the recipient's address.
     * @param AttentionItem_statusCode|null $value Value to set for the statusCode property.
    */
    public function setStatusCode(?AttentionItem_statusCode $value): void {
        $this->getBackingStore()->set('statusCode', $value);
    }

    /**
     * Sets the streamId property value. The Import stream a `connectionImportStreamNotOffered` item is about, by its stable identifier
     * @param string|null $value Value to set for the streamId property.
    */
    public function setStreamId(?string $value): void {
        $this->getBackingStore()->set('streamId', $value);
    }

    /**
     * Sets the streamName property value. The name the adapter's manifest last gave that Import stream
     * @param string|null $value Value to set for the streamName property.
    */
    public function setStreamName(?string $value): void {
        $this->getBackingStore()->set('streamName', $value);
    }

    /**
     * Sets the topicId property value. The topic a `connectionTopicNotOffered` item is about, by its stable identifier
     * @param string|null $value Value to set for the topicId property.
    */
    public function setTopicId(?string $value): void {
        $this->getBackingStore()->set('topicId', $value);
    }

    /**
     * Sets the topicName property value. The name the adapter's manifest last gave that topic
     * @param string|null $value Value to set for the topicName property.
    */
    public function setTopicName(?string $value): void {
        $this->getBackingStore()->set('topicName', $value);
    }

}
