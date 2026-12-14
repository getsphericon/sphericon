<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * What the Test send of an email broadcast did
*/
class TestSendEmailBroadcastResult implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TestSendEmailBroadcastResult and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TestSendEmailBroadcastResult
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TestSendEmailBroadcastResult {
        return new TestSendEmailBroadcastResult();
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
     * Gets the captured property value. true when the Integration the broadcast sends through keeps what it is sent (a Test inbox):the preview was captured there, not sent to the address named.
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getBooleanValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'sender' => fn(ParseNode $n) => $o->setSender($n->getEnumValue(TestSendSender::class)),
        ];
    }

    /**
     * Gets the from property value. The From address of the preview: the Workspace's own on a verified Sending domain, or else theSystem sender, which is not the address Contacts will see (ADR 0041). It is the Systemsender's address exactly when `sender` is `system`.
     * @return string|null
    */
    public function getFrom(): ?string {
        $val = $this->getBackingStore()->get('from');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'from'");
    }

    /**
     * Gets the sender property value. The sender that made the Test send: the System sender, or the Integration the broadcast sends through (ADR 0256)
     * @return TestSendSender|null
    */
    public function getSender(): ?TestSendSender {
        $val = $this->getBackingStore()->get('sender');
        if (is_null($val) || $val instanceof TestSendSender) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sender'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('captured', $this->getCaptured());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeEnumValue('sender', $this->getSender());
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
     * Sets the captured property value. true when the Integration the broadcast sends through keeps what it is sent (a Test inbox):the preview was captured there, not sent to the address named.
     * @param bool|null $value Value to set for the captured property.
    */
    public function setCaptured(?bool $value): void {
        $this->getBackingStore()->set('captured', $value);
    }

    /**
     * Sets the from property value. The From address of the preview: the Workspace's own on a verified Sending domain, or else theSystem sender, which is not the address Contacts will see (ADR 0041). It is the Systemsender's address exactly when `sender` is `system`.
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the sender property value. The sender that made the Test send: the System sender, or the Integration the broadcast sends through (ADR 0256)
     * @param TestSendSender|null $value Value to set for the sender property.
    */
    public function setSender(?TestSendSender $value): void {
        $this->getBackingStore()->set('sender', $value);
    }

}
